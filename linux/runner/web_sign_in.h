#ifndef RUNNER_WEB_SIGN_IN_H_
#define RUNNER_WEB_SIGN_IN_H_

#include <flutter_linux/flutter_linux.h>

#include <memory>

// Owns the yesplaymusic/websignin channel and the single active helper
// process. The helper is separate so the main executable has no WebKitGTK
// linkage; systems without WebKitGTK can still run YesPlayMusic.
class WebSignInController {
 public:
  explicit WebSignInController(FlBinaryMessenger* messenger);
  ~WebSignInController();

  WebSignInController(const WebSignInController&) = delete;
  WebSignInController& operator=(const WebSignInController&) = delete;

 private:
  class Request;

  static void MethodCall(FlMethodChannel* channel, FlMethodCall* call,
                         gpointer user_data);
  void HandleMethodCall(FlMethodCall* call);

  FlMethodChannel* channel_ = nullptr;
  std::unique_ptr<Request> active_;
};

#endif  // RUNNER_WEB_SIGN_IN_H_
