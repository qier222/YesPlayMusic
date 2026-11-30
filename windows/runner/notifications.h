#ifndef RUNNER_NOTIFICATIONS_H_
#define RUNNER_NOTIFICATIONS_H_

#include <flutter/binary_messenger.h>
#include <flutter/encodable_value.h>
#include <flutter/method_channel.h>

#include <memory>

// Delivers track-change system notifications via Windows Toast notifications.
class WindowsNotifications {
 public:
  explicit WindowsNotifications(flutter::BinaryMessenger* messenger);
  ~WindowsNotifications();

  WindowsNotifications(const WindowsNotifications&) = delete;
  WindowsNotifications& operator=(const WindowsNotifications&) = delete;

 private:
  void Show(const flutter::EncodableMap& args);

  std::unique_ptr<flutter::MethodChannel<flutter::EncodableValue>> channel_;
};

#endif  // RUNNER_NOTIFICATIONS_H_
