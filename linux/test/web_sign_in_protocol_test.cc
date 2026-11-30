#include "web_sign_in_protocol.h"

#include <cassert>
#include <cstdio>
#include <string>

namespace {

using ypm_web_sign_in::CookieCheckGate;
using ypm_web_sign_in::FrameParseStatus;
using ypm_web_sign_in::HexDecode;
using ypm_web_sign_in::HexEncode;
using ypm_web_sign_in::ParseResultFrame;
using ypm_web_sign_in::ResultFrame;
using ypm_web_sign_in::kMaxFrameBytes;
using ypm_web_sign_in::kMaxNoiseBytes;
using ypm_web_sign_in::kProtocolMagic;

std::string SuccessFrame(const std::string& cookie) {
  return std::string(kProtocolMagic) + "\nok=" + HexEncode(cookie) + "\nend\n";
}

std::string ErrorFrame(const std::string& code, const std::string& message) {
  return std::string(kProtocolMagic) + "\ncode=" + HexEncode(code) +
         "\nerror=" + HexEncode(message) + "\nend\n";
}

}  // namespace

int main() {
  {
    const std::string binary("\0\x01\xff", 3);
    std::string decoded;
    assert(HexDecode(HexEncode(binary), &decoded));
    assert(decoded == binary);
    assert(HexDecode("", &decoded));
    assert(decoded.empty());
    assert(!HexDecode("0", &decoded));
    assert(!HexDecode("zz", &decoded));
  }

  {
    ResultFrame frame;
    const std::string input = SuccessFrame("sid=1; theme=dark");
    assert(ParseResultFrame(input, &frame) == FrameParseStatus::kComplete);
    assert(frame.success);
    assert(frame.cookie == "sid=1; theme=dark");
    assert(frame.consumed_bytes == input.size());
  }

  {
    ResultFrame frame;
    const std::string input = ErrorFrame("cancelled", "closed");
    assert(ParseResultFrame(input, &frame) == FrameParseStatus::kComplete);
    assert(!frame.success);
    assert(frame.code == "cancelled");
    assert(frame.message == "closed");
  }

  {
    ResultFrame frame;
    const std::string input = SuccessFrame("sid=1");
    const std::size_t split = input.find("end") + 1;
    assert(ParseResultFrame(input.substr(0, split), &frame) ==
           FrameParseStatus::kIncomplete);
    assert(ParseResultFrame(input, &frame) == FrameParseStatus::kComplete);
  }

  {
    ResultFrame frame;
    const std::string input = SuccessFrame("sid=1") + "noise that keeps the pipe open";
    assert(ParseResultFrame(input, &frame) == FrameParseStatus::kComplete);
    assert(frame.cookie == "sid=1");
  }

  {
    ResultFrame frame;
    const std::string input = "webkit auxiliary noise\n" + SuccessFrame("sid=1");
    assert(ParseResultFrame(input, &frame) == FrameParseStatus::kComplete);
    assert(frame.cookie == "sid=1");
  }

  {
    ResultFrame frame;
    assert(ParseResultFrame("ordinary noise", &frame) ==
           FrameParseStatus::kIncomplete);
    assert(ParseResultFrame(std::string(kMaxNoiseBytes + 1, 'x'), &frame) ==
           FrameParseStatus::kTooLarge);
  }

  {
    ResultFrame frame;
    assert(ParseResultFrame(std::string(kProtocolMagic) + "\nok=0\nend\n",
                            &frame) == FrameParseStatus::kMalformed);
    assert(ParseResultFrame(std::string(kProtocolMagic) + "\nok=zz\nend\n",
                            &frame) == FrameParseStatus::kMalformed);
    assert(ParseResultFrame(std::string(kProtocolMagic) + "\nunknown=\nend\n",
                            &frame) == FrameParseStatus::kMalformed);
    assert(ParseResultFrame(std::string(kProtocolMagic) + "\nend\n", &frame) ==
           FrameParseStatus::kMalformed);
    assert(ParseResultFrame(std::string(kProtocolMagic) +
                                "\nok=\nerror=\nend\n",
                            &frame) == FrameParseStatus::kMalformed);
  }

  {
    ResultFrame frame;
    const std::string oversized_cookie((kMaxFrameBytes / 2) + 1024, 'x');
    assert(ParseResultFrame(SuccessFrame(oversized_cookie), &frame) ==
           FrameParseStatus::kTooLarge);
  }

  {
    CookieCheckGate gate;
    assert(gate.Begin());
    assert(!gate.Begin());
    assert(!gate.Begin());
    assert(gate.Finish());
    assert(gate.Begin());
    assert(!gate.Finish());
  }

  std::puts("web_sign_in_protocol_test: ok");
  return 0;
}
