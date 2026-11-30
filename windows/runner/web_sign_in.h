#ifndef RUNNER_WEB_SIGN_IN_H_
#define RUNNER_WEB_SIGN_IN_H_

#include <flutter/encodable_value.h>
#include <flutter/method_channel.h>

#include <memory>
#include <windows.h>

class WebSignInSession;

// Owns the yesplaymusic/websignin channel and the single active sign-in
// request. Sessions finish their own method result exactly once; a settled
// session is kept only until the next request or shutdown.
class WebSignInHost {
 public:
  WebSignInHost(flutter::BinaryMessenger* messenger, HWND parent_window);
  ~WebSignInHost();

  WebSignInHost(const WebSignInHost&) = delete;
  WebSignInHost& operator=(const WebSignInHost&) = delete;

 private:
  void HandleMethodCall(
      const flutter::MethodCall<flutter::EncodableValue>& call,
      std::unique_ptr<flutter::MethodResult<flutter::EncodableValue>> result);

  HWND parent_window_;
  std::unique_ptr<flutter::MethodChannel<flutter::EncodableValue>> channel_;
  std::shared_ptr<WebSignInSession> active_;
};

#endif  // RUNNER_WEB_SIGN_IN_H_
