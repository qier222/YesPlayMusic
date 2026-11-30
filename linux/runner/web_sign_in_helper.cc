// Standalone WebKitGTK sign-in helper. Keeping WebKitGTK linkage here rather
// than in the main executable lets YesPlayMusic run on systems where the
// optional sign-in runtime is not installed.

#include <gtk/gtk.h>
#include <webkit2/webkit2.h>

#include <ctype.h>
#include <string.h>

#include <signal.h>
#include <sys/prctl.h>
#include <unistd.h>

#include <iostream>
#include <set>
#include <string>
#include <utility>
#include <vector>

#include "web_sign_in_protocol.h"

using ypm_web_sign_in::CookieCheckGate;
using ypm_web_sign_in::HexDecode;
using ypm_web_sign_in::HexEncode;
using ypm_web_sign_in::kProtocolMagic;

namespace {

constexpr guint kCookiePollDelayMs = 500;

struct Options {
  std::string url;
  std::string cookies_of;
  std::string user_agent;
  std::string title;
  std::vector<std::string> until;
  long long parent_pid = 0;
};

struct SignInState {
  Options options;
  WebKitWebContext* context = nullptr;
  WebKitCookieManager* cookies = nullptr;
  GtkWidget* window = nullptr;
  GtkWidget* web_view = nullptr;
  CookieCheckGate cookie_check;
  bool user_closing = false;
  bool finished = false;
};

bool HasScheme(const std::string& url, const char* scheme) {
  const size_t length = strlen(scheme);
  if (url.size() < length) return false;
  for (size_t i = 0; i < length; i++) {
    if (tolower(static_cast<unsigned char>(url[i])) != scheme[i]) return false;
  }
  return true;
}

bool IsHttpUrl(const std::string& url) {
  return HasScheme(url, "https://") || HasScheme(url, "http://");
}

bool ParseOptions(std::istream& input, Options* options) {
  std::string line;
  if (!std::getline(input, line) || line != kProtocolMagic) return false;
  bool ended = false;
  while (std::getline(input, line)) {
    if (!line.empty() && line.back() == '\r') line.pop_back();
    if (line == "end") {
      ended = true;
      break;
    }
    const size_t equals = line.find('=');
    if (equals == std::string::npos) return false;
    const std::string key = line.substr(0, equals);
    const std::string value = line.substr(equals + 1);
    if (key == "parent") {
      try {
        options->parent_pid = std::stoll(value);
      } catch (...) {
        return false;
      }
      continue;
    }
    std::string decoded;
    if (!HexDecode(value, &decoded)) return false;
    if (key == "url") {
      options->url = decoded;
    } else if (key == "cookiesOf") {
      options->cookies_of = decoded;
    } else if (key == "userAgent") {
      options->user_agent = decoded;
    } else if (key == "title") {
      options->title = decoded;
    } else if (key == "until") {
      if (decoded.empty()) return false;
      options->until.push_back(decoded);
    }
  }
  return ended && !options->url.empty() && !options->cookies_of.empty() &&
         !options->until.empty() && IsHttpUrl(options->url) &&
         IsHttpUrl(options->cookies_of);
}

void WriteErrorUnlocked(const std::string& code, const std::string& message) {
  std::cout << kProtocolMagic << '\n'
            << "code=" << HexEncode(code) << '\n'
            << "error=" << HexEncode(message) << '\n'
            << "end\n";
  std::cout.flush();
}

void FinishError(SignInState* state, const std::string& code,
                 const std::string& message) {
  if (state->finished) return;
  state->finished = true;
  WriteErrorUnlocked(code, message);
  gtk_main_quit();
}

void FinishSuccess(SignInState* state, const std::string& cookie) {
  if (state->finished) return;
  state->finished = true;
  std::cout << kProtocolMagic << '\n'
            << "ok=" << HexEncode(cookie) << '\n'
            << "end\n";
  std::cout.flush();
  gtk_main_quit();
}

void CheckCookies(SignInState* state);

void CookiesReady(GObject* source, GAsyncResult* result, gpointer user_data) {
  SignInState* state = static_cast<SignInState*>(user_data);
  const bool recheck = state->cookie_check.Finish();
  if (state->finished) return;

  GError* error = nullptr;
  GList* cookies = webkit_cookie_manager_get_cookies_finish(
      WEBKIT_COOKIE_MANAGER(source), result, &error);
  if (error != nullptr) {
    g_error_free(error);
    if (recheck) CheckCookies(state);
    return;
  }

  std::set<std::string> names;
  std::string header;
  for (GList* item = cookies; item != nullptr; item = item->next) {
    SoupCookie* cookie = static_cast<SoupCookie*>(item->data);
    const char* name = soup_cookie_get_name(cookie);
    const char* value = soup_cookie_get_value(cookie);
    if (name == nullptr) continue;
    names.insert(name);
    if (!header.empty()) header += "; ";
    header += name;
    header.push_back('=');
    if (value != nullptr) header += value;
  }
  if (cookies != nullptr) {
    g_list_free_full(cookies, reinterpret_cast<GDestroyNotify>(soup_cookie_free));
  }

  bool complete = true;
  for (const std::string& name : state->options.until) {
    if (names.find(name) == names.end()) {
      complete = false;
      break;
    }
  }
  if (complete) {
    FinishSuccess(state, header);
  } else if (recheck) {
    CheckCookies(state);
  }
}

void CheckCookies(SignInState* state) {
  if (state->finished || state->cookies == nullptr) return;
  if (!state->cookie_check.Begin()) return;
  webkit_cookie_manager_get_cookies(state->cookies,
                                    state->options.cookies_of.c_str(), nullptr,
                                    CookiesReady, state);
}

gboolean CookiePollTick(gpointer user_data) {
  CheckCookies(static_cast<SignInState*>(user_data));
  return G_SOURCE_CONTINUE;
}

void CookiesChanged(WebKitCookieManager*, gpointer user_data) {
  CheckCookies(static_cast<SignInState*>(user_data));
}

void LoadChanged(WebKitWebView*, WebKitLoadEvent event,
                 gpointer user_data) {
  if (event == WEBKIT_LOAD_FINISHED) {
    CheckCookies(static_cast<SignInState*>(user_data));
  }
}

gboolean LoadFailed(WebKitWebView*, WebKitLoadEvent, gchar*, GError* error,
                    gpointer user_data) {
  SignInState* state = static_cast<SignInState*>(user_data);
  if (state->finished || state->user_closing) return TRUE;
  if (error != nullptr &&
      g_error_matches(error, WEBKIT_NETWORK_ERROR,
                      WEBKIT_NETWORK_ERROR_CANCELLED)) {
    return TRUE;
  }
  FinishError(state, "navigation_error", "could not load the sign-in page");
  return TRUE;
}

gboolean LoadFailedWithTlsErrors(WebKitWebView*, gchar*, GTlsCertificate*,
                                 GTlsCertificateFlags, gpointer user_data) {
  FinishError(static_cast<SignInState*>(user_data), "navigation_error",
              "could not load the sign-in page securely");
  return TRUE;
}

gboolean DeleteEvent(GtkWidget*, GdkEvent*, gpointer user_data) {
  static_cast<SignInState*>(user_data)->user_closing = true;
  return FALSE;
}

void WindowDestroyed(GtkWidget*, gpointer user_data) {
  SignInState* state = static_cast<SignInState*>(user_data);
  FinishError(state, "cancelled", "the sign-in window was closed");
}

void InstallParentDeathWatch(long long parent_pid) {
  if (parent_pid <= 0) return;
  prctl(PR_SET_PDEATHSIG, SIGTERM);
  // If the parent already died before PR_SET_PDEATHSIG was installed, Linux
  // has re-parented this helper. Exit instead of becoming a permanent orphan.
  if (getppid() != parent_pid) _exit(2);
}

}  // namespace

int main(int argc, char** argv) {
  Options options;
  if (!ParseOptions(std::cin, &options)) {
    WriteErrorUnlocked("invalid_args", "invalid web sign-in arguments");
    return 1;
  }
  InstallParentDeathWatch(options.parent_pid);

  if (!gtk_init_check(&argc, &argv)) {
    WriteErrorUnlocked("unavailable", "could not open the sign-in window display");
    return 1;
  }

  SignInState state;
  state.options = std::move(options);
  state.context = webkit_web_context_new_ephemeral();
  if (state.context == nullptr) {
    WriteErrorUnlocked("unavailable", "WebKitGTK 4.1 is required for web sign-in");
    return 1;
  }
  state.cookies = webkit_web_context_get_cookie_manager(state.context);
  if (state.cookies == nullptr) {
    WriteErrorUnlocked("unavailable", "WebKitGTK cookies are unavailable");
    return 1;
  }

  state.window = gtk_window_new(GTK_WINDOW_TOPLEVEL);
  gtk_window_set_default_size(GTK_WINDOW(state.window), 480, 700);
  const std::string title = state.options.title.empty()
                                ? "登录"
                                : "登录 " + state.options.title;
  gtk_window_set_title(GTK_WINDOW(state.window), title.c_str());

  state.web_view = webkit_web_view_new_with_context(state.context);
  if (!state.options.user_agent.empty()) {
    webkit_settings_set_user_agent(
        webkit_web_view_get_settings(WEBKIT_WEB_VIEW(state.web_view)),
        state.options.user_agent.c_str());
  }
  gtk_container_add(GTK_CONTAINER(state.window), state.web_view);

  g_signal_connect(state.window, "delete-event", G_CALLBACK(DeleteEvent),
                   &state);
  g_signal_connect(state.window, "destroy", G_CALLBACK(WindowDestroyed),
                   &state);
  g_signal_connect(state.cookies, "changed", G_CALLBACK(CookiesChanged),
                   &state);
  g_signal_connect(state.web_view, "load-changed", G_CALLBACK(LoadChanged),
                   &state);
  g_signal_connect(state.web_view, "load-failed", G_CALLBACK(LoadFailed),
                   &state);
  g_signal_connect(state.web_view, "load-failed-with-tls-errors",
                   G_CALLBACK(LoadFailedWithTlsErrors), &state);
  g_timeout_add(kCookiePollDelayMs, CookiePollTick, &state);

  gtk_widget_show_all(state.window);
  webkit_web_view_load_uri(WEBKIT_WEB_VIEW(state.web_view),
                           state.options.url.c_str());
  gtk_main();
  return state.finished ? 0 : 1;
}
