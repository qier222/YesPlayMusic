#include "web_sign_in.h"

#include <errno.h>
#include <unistd.h>

#include <algorithm>
#include <memory>
#include <sstream>
#include <string>
#include <utility>
#include <vector>

#include "web_sign_in_child.h"
#include "web_sign_in_protocol.h"

using ypm_web_sign_in::FrameParseStatus;
using ypm_web_sign_in::HelperChildProcess;
using ypm_web_sign_in::HexEncode;
using ypm_web_sign_in::ParseResultFrame;
using ypm_web_sign_in::ResultFrame;
using ypm_web_sign_in::kProtocolMagic;

namespace {

constexpr char kHelperName[] = "yesplaymusic-web-sign-in";
constexpr size_t kMaxBufferedOutput =
    ypm_web_sign_in::kMaxNoiseBytes + ypm_web_sign_in::kMaxFrameBytes + 4096;

const gchar* LookupString(FlValue* map, const gchar* key) {
  if (map == nullptr || fl_value_get_type(map) != FL_VALUE_TYPE_MAP) {
    return nullptr;
  }
  FlValue* value = fl_value_lookup_string(map, key);
  if (value == nullptr || fl_value_get_type(value) != FL_VALUE_TYPE_STRING) {
    return nullptr;
  }
  return fl_value_get_string(value);
}

bool WriteAll(int fd, const std::string& text) {
  size_t written = 0;
  while (written < text.size()) {
    const ssize_t n = write(fd, text.data() + written, text.size() - written);
    if (n < 0 && errno == EINTR) continue;
    if (n <= 0) return false;
    written += static_cast<size_t>(n);
  }
  return true;
}

std::string HelperPath() {
  g_autofree gchar* executable = g_file_read_link("/proc/self/exe", nullptr);
  if (executable == nullptr) return "";
  g_autofree gchar* directory = g_path_get_dirname(executable);
  g_autofree gchar* helper =
      g_build_filename(directory, kHelperName, nullptr);
  return helper == nullptr ? "" : helper;
}

}  // namespace

class WebSignInController::Request {
 public:
  Request(FlMethodCall* call, std::string url, std::string cookies_of,
          std::vector<std::string> until, std::string user_agent,
          std::string title)
      : call_(FL_METHOD_CALL(g_object_ref(call))),
        url_(std::move(url)),
        cookies_of_(std::move(cookies_of)),
        until_(std::move(until)),
        user_agent_(std::move(user_agent)),
        title_(std::move(title)),
        stdout_text_(g_string_new(nullptr)) {}

  ~Request() {
    if (child_process_ != nullptr) {
      child_process_->TerminateAndDetach();
      child_process_.reset();
    }
    if (output_watch_ != 0) g_source_remove(output_watch_);
    if (stdout_channel_ != nullptr) {
      g_io_channel_shutdown(stdout_channel_, TRUE, nullptr);
      g_io_channel_unref(stdout_channel_);
    }
    if (stdin_fd_ >= 0) close(stdin_fd_);
    g_string_free(stdout_text_, TRUE);
    g_object_unref(call_);
  }

  bool completed() const { return completed_; }

  void Start() {
    const std::string helper = HelperPath();
    if (helper.empty()) {
      CompleteError("helper_unavailable", "could not locate the web sign-in helper");
      return;
    }

    gchar* argv[] = {const_cast<gchar*>(helper.c_str()), nullptr};
    GError* error = nullptr;
    GPid pid = 0;
    const gboolean spawned = g_spawn_async_with_pipes(
        nullptr, argv, nullptr,
        static_cast<GSpawnFlags>(G_SPAWN_DO_NOT_REAP_CHILD |
                                 G_SPAWN_STDERR_TO_DEV_NULL),
        nullptr, nullptr, &pid, &stdin_fd_, &stdout_fd_, nullptr, &error);
    if (!spawned) {
      CompleteError("helper_unavailable",
                    "the web sign-in helper could not start; WebKitGTK 4.1 may be missing");
      if (error != nullptr) g_error_free(error);
      return;
    }

    child_process_ = HelperChildProcess::Adopt(pid);
    if (child_process_ == nullptr) {
      close(stdin_fd_);
      stdin_fd_ = -1;
      close(stdout_fd_);
      stdout_fd_ = -1;
      CompleteError("helper_unavailable", "could not monitor the web sign-in helper");
      return;
    }
    child_process_->SetExitCallback([this]() { ChildExited(); });

    std::ostringstream input;
    input << kProtocolMagic << '\n'
          << "url=" << HexEncode(url_) << '\n'
          << "cookiesOf=" << HexEncode(cookies_of_) << '\n'
          << "userAgent=" << HexEncode(user_agent_) << '\n'
          << "title=" << HexEncode(title_) << '\n'
          << "parent=" << static_cast<long long>(getpid()) << '\n';
    for (const std::string& name : until_) {
      input << "until=" << HexEncode(name) << '\n';
    }
    input << "end\n";

    if (!WriteAll(stdin_fd_, input.str())) {
      close(stdin_fd_);
      stdin_fd_ = -1;
      close(stdout_fd_);
      stdout_fd_ = -1;
      child_process_->TerminateAndDetach();
      child_process_.reset();
      CompleteError("helper_unavailable", "could not talk to the web sign-in helper");
      return;
    }
    close(stdin_fd_);
    stdin_fd_ = -1;

    stdout_channel_ = g_io_channel_unix_new(stdout_fd_);
    stdout_fd_ = -1;  // The channel now owns the descriptor.
    g_io_channel_set_encoding(stdout_channel_, nullptr, nullptr);
    g_io_channel_set_flags(stdout_channel_, G_IO_FLAG_NONBLOCK, nullptr);
    output_watch_ = g_io_add_watch(
        stdout_channel_,
        static_cast<GIOCondition>(G_IO_IN | G_IO_HUP | G_IO_ERR),
        OutputReady, this);
  }

  void Cancel() {
    CompleteError("cancelled", "the sign-in window was closed");
  }

 private:
  static gboolean OutputReady(GIOChannel*, GIOCondition condition,
                              gpointer user_data) {
    Request* self = static_cast<Request*>(user_data);
    self->ReadOutput();
    self->TryParseOutput(false);
    if (self->completed_) {
      self->output_watch_ = 0;
      return G_SOURCE_REMOVE;
    }
    if ((condition & (G_IO_HUP | G_IO_ERR)) != 0 || self->output_eof_) {
      self->output_eof_ = true;
      self->TryParseOutput(true);
      self->output_watch_ = 0;
      return G_SOURCE_REMOVE;
    }
    return G_SOURCE_CONTINUE;
  }

  void ChildExited() {
    if (!completed_) {
      ReadOutput();
      output_eof_ = true;
      TryParseOutput(true);
    }
  }

  void ReadOutput() {
    if (stdout_channel_ == nullptr || output_eof_ || output_overflow_) return;
    while (true) {
      gchar buffer[4096];
      gsize bytes_read = 0;
      GError* error = nullptr;
      const GIOStatus status = g_io_channel_read_chars(
          stdout_channel_, buffer, sizeof(buffer), &bytes_read, &error);
      if (bytes_read > 0) {
        const size_t used = stdout_text_->len;
        const size_t capacity =
            used < kMaxBufferedOutput ? kMaxBufferedOutput - used : 0;
        const size_t accepted =
            std::min(static_cast<size_t>(bytes_read), capacity);
        if (accepted > 0) {
          g_string_append_len(stdout_text_, buffer, accepted);
        }
        if (accepted < bytes_read) {
          output_overflow_ = true;
        }
      }
      if (error != nullptr) g_error_free(error);
      if (status == G_IO_STATUS_EOF) {
        output_eof_ = true;
        return;
      }
      if (status == G_IO_STATUS_AGAIN || status == G_IO_STATUS_ERROR ||
          output_overflow_) {
        return;
      }
      if (bytes_read == 0) return;
    }
  }

  void TryParseOutput(bool final) {
    if (completed_) return;

    ResultFrame frame;
    const std::string output(stdout_text_->str, stdout_text_->len);
    const FrameParseStatus status = ParseResultFrame(output, &frame);
    if (status == FrameParseStatus::kComplete) {
      if (frame.success) {
        CompleteSuccess(frame.cookie);
      } else {
        CompleteError(frame.code, frame.message);
      }
      return;
    }
    if (status == FrameParseStatus::kMalformed ||
        status == FrameParseStatus::kTooLarge || output_overflow_) {
      CompleteError("helper_unavailable",
                    "the web sign-in helper returned invalid output");
      return;
    }
    if (final) {
      if (output.empty()) {
        CompleteError("helper_unavailable",
                      "the web sign-in helper could not start; WebKitGTK 4.1 may be missing");
      } else {
        CompleteError("helper_unavailable",
                      "the web sign-in helper exited without a result");
      }
    }
  }

  void CompleteSuccess(const std::string& cookie) {
    if (completed_) return;
    completed_ = true;
    g_autoptr(FlValue) result = fl_value_new_string(cookie.c_str());
    fl_method_call_respond_success(call_, result, nullptr);
  }

  void CompleteError(const std::string& code, const std::string& message) {
    if (completed_) return;
    completed_ = true;
    fl_method_call_respond_error(call_, code.c_str(), message.c_str(), nullptr,
                                 nullptr);
  }

  FlMethodCall* call_ = nullptr;
  std::string url_;
  std::string cookies_of_;
  std::vector<std::string> until_;
  std::string user_agent_;
  std::string title_;

  std::shared_ptr<HelperChildProcess> child_process_;
  int stdin_fd_ = -1;
  int stdout_fd_ = -1;
  GIOChannel* stdout_channel_ = nullptr;
  guint output_watch_ = 0;
  bool output_eof_ = false;
  bool output_overflow_ = false;
  bool completed_ = false;
  GString* stdout_text_ = nullptr;
};

WebSignInController::WebSignInController(FlBinaryMessenger* messenger) {
  g_autoptr(FlStandardMethodCodec) codec = fl_standard_method_codec_new();
  channel_ = fl_method_channel_new(messenger, "yesplaymusic/websignin",
                                   FL_METHOD_CODEC(codec));
  fl_method_channel_set_method_call_handler(channel_, MethodCall, this,
                                            nullptr);
}

WebSignInController::~WebSignInController() {
  if (active_ != nullptr && !active_->completed()) active_->Cancel();
  active_.reset();
  // The messenger keeps its own reference to the channel, so detach this
  // controller before releasing our reference.
  fl_method_channel_set_method_call_handler(channel_, nullptr, nullptr,
                                            nullptr);
  g_clear_object(&channel_);
}

void WebSignInController::MethodCall(FlMethodChannel*,
                                     FlMethodCall* call, gpointer user_data) {
  static_cast<WebSignInController*>(user_data)->HandleMethodCall(call);
}

void WebSignInController::HandleMethodCall(FlMethodCall* call) {
  if (g_strcmp0(fl_method_call_get_name(call), "open") != 0) {
    fl_method_call_respond_not_implemented(call, nullptr);
    return;
  }
  if (active_ != nullptr) {
    if (!active_->completed()) {
      fl_method_call_respond_error(call, "busy",
                                   "another sign-in window is open", nullptr,
                                   nullptr);
      return;
    }
    active_.reset();
  }

  FlValue* args = fl_method_call_get_args(call);
  const gchar* url = LookupString(args, "url");
  const gchar* cookies_of = LookupString(args, "cookiesOf");
  FlValue* until_value =
      args != nullptr && fl_value_get_type(args) == FL_VALUE_TYPE_MAP
          ? fl_value_lookup_string(args, "until")
          : nullptr;
  bool valid = url != nullptr && cookies_of != nullptr &&
               until_value != nullptr &&
               fl_value_get_type(until_value) == FL_VALUE_TYPE_LIST &&
               fl_value_get_length(until_value) > 0;

  std::vector<std::string> until;
  if (valid) {
    for (size_t i = 0; i < fl_value_get_length(until_value); i++) {
      FlValue* item = fl_value_get_list_value(until_value, i);
      if (item == nullptr || fl_value_get_type(item) != FL_VALUE_TYPE_STRING ||
          fl_value_get_string(item)[0] == '\0') {
        valid = false;
        break;
      }
      until.emplace_back(fl_value_get_string(item));
    }
  }
  if (!valid) {
    fl_method_call_respond_error(call, "invalid_args",
                                 "invalid web sign-in arguments", nullptr,
                                 nullptr);
    return;
  }

  const gchar* user_agent = LookupString(args, "userAgent");
  const gchar* title = LookupString(args, "title");
  active_.reset(new Request(call, url, cookies_of, std::move(until),
                            user_agent == nullptr ? "" : user_agent,
                            title == nullptr ? "" : title));
  active_->Start();
}
