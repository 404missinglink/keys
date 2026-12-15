class Keys < Formula
  desc "Terminal SSH key manager backed by OpenSSH"
  homepage "https://github.com/404missinglink/keys"
  version "0.1.3"

  on_macos do
    on_arm do
      url "https://github.com/404missinglink/keys/releases/download/v0.1.3/keys_0.1.3_darwin_arm64.tar.gz"
      sha256 "2d98b46b48d27fed36584a5a544e6ac2e4c9b0f17e1e63abebfc6c085e18fd49"
    end
    on_intel do
      url "https://github.com/404missinglink/keys/releases/download/v0.1.3/keys_0.1.3_darwin_amd64.tar.gz"
      sha256 "e59f190cdf7c068ad342d8161aebbcfe27a672a06292f64d4b648355d5a128ab"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/404missinglink/keys/releases/download/v0.1.3/keys_0.1.3_linux_arm64.tar.gz"
      sha256 "d5c4247ae47f0bf148530ebfd41c64da133e43b927e81cbf70979e245e7ca00e"
    end
    on_intel do
      url "https://github.com/404missinglink/keys/releases/download/v0.1.3/keys_0.1.3_linux_amd64.tar.gz"
      sha256 "53b47db0247f316a1af86c536fb850c55ae68d5556167c9bb3d51996b5c5bf89"
    end
  end

  def install
    bin.install "keys"
  end

  test do
    assert_match "keys create", shell_output("#{bin}/keys --help")
  end
end
