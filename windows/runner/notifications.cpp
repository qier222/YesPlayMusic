#include "notifications.h"

#include <flutter/standard_method_codec.h>
#include <windows.h>
#include <winrt/Windows.Data.Xml.Dom.h>
#include <winrt/Windows.UI.Notifications.h>

#include <string>

namespace {

constexpr wchar_t kAppUserModelId[] = L"0xTangerine.YesPlayMusic";
constexpr wchar_t kToastGroup[] = L"yesplaymusic";
constexpr wchar_t kDefaultTag[] = L"track_change";

std::wstring Utf16FromUtf8(const std::string& s) {
  if (s.empty()) return std::wstring();
  const int n = ::MultiByteToWideChar(CP_UTF8, 0, s.data(),
                                      static_cast<int>(s.size()), nullptr, 0);
  if (n <= 0) return std::wstring();
  std::wstring out(n, L'\0');
  ::MultiByteToWideChar(CP_UTF8, 0, s.data(), static_cast<int>(s.size()),
                        out.data(), n);
  return out;
}

std::wstring ReadString(const flutter::EncodableMap& args, const char* key) {
  const auto it = args.find(flutter::EncodableValue(key));
  if (it == args.end()) return std::wstring();
  const auto* str = std::get_if<std::string>(&it->second);
  return str ? Utf16FromUtf8(*str) : std::wstring();
}

}  // namespace

WindowsNotifications::WindowsNotifications(flutter::BinaryMessenger* messenger)
    : channel_(std::make_unique<flutter::MethodChannel<flutter::EncodableValue>>(
          messenger, "yesplaymusic/notifications",
          &flutter::StandardMethodCodec::GetInstance())) {
  channel_->SetMethodCallHandler(
      [this](const flutter::MethodCall<flutter::EncodableValue>& call,
             std::unique_ptr<flutter::MethodResult<flutter::EncodableValue>>
                 result) {
        if (call.method_name() == "show") {
          if (const auto* args =
                  std::get_if<flutter::EncodableMap>(call.arguments())) {
            Show(*args);
          }
          result->Success();
          return;
        }
        result->NotImplemented();
      });
}

WindowsNotifications::~WindowsNotifications() {
  if (channel_) {
    channel_->SetMethodCallHandler(nullptr);
  }
}

void WindowsNotifications::Show(const flutter::EncodableMap& args) {
  const std::wstring title = ReadString(args, "title");
  if (title.empty()) return;
  const std::wstring body = ReadString(args, "body");
  const std::wstring artwork_path = ReadString(args, "artworkPath");

  try {
    winrt::Windows::Data::Xml::Dom::XmlDocument doc;
    doc.LoadXml(
        L"<toast><visual><binding template=\"ToastGeneric\"></binding></visual>"
        L"<audio silent=\"true\"/></toast>");
    if (auto binding = doc.SelectSingleNode(L"/toast/visual/binding")) {
      auto add_text = [&](const std::wstring& value) {
        if (value.empty()) return;
        auto el = doc.CreateElement(L"text");
        el.InnerText(value);
        binding.AppendChild(el);
      };
      add_text(title);
      add_text(body);
      if (!artwork_path.empty() &&
          ::GetFileAttributesW(artwork_path.c_str()) !=
              INVALID_FILE_ATTRIBUTES) {
        std::wstring uri = L"file:///";
        uri.reserve(uri.size() + artwork_path.size());
        for (wchar_t ch : artwork_path) {
          uri.push_back(ch == L'\\' ? L'/' : ch);
        }
        auto img = doc.CreateElement(L"image");
        img.SetAttribute(L"placement", L"appLogoOverride");
        img.SetAttribute(L"src", uri);
        binding.AppendChild(img);
      }
    }
    winrt::Windows::UI::Notifications::ToastNotification toast(doc);
    toast.Tag(kDefaultTag);
    toast.Group(kToastGroup);
    winrt::Windows::UI::Notifications::ToastNotificationManager::
        CreateToastNotifier(kAppUserModelId)
            .Show(toast);
  } catch (...) {
    // Notification delivery is best-effort.
  }
}
