class Keys < Formula
  desc "Terminal SSH key manager backed by OpenSSH"
  homepage "https://github.com/404missinglink/keys"
  version "0.1.5"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/404missinglink/keys/releases/download/v0.1.5/keys_0.1.5_darwin_arm64.tar.gz"
      sha256 "40caec1cc1c767db6497da335c3123d55ada955938101b471663c0f79a6dae05"
    end
    on_intel do
      url "https://github.com/404missinglink/keys/releases/download/v0.1.5/keys_0.1.5_darwin_amd64.tar.gz"
      sha256 "969c824d5755c0d58d7b75bdf97b63e9b8e839ca96b93f9606e3499b47a0dae6"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/404missinglink/keys/releases/download/v0.1.5/keys_0.1.5_linux_arm64.tar.gz"
      sha256 "282ca0e23ffb1367bf1fd4e24ecf292c9c4788b2eb5c4a60240aec00b4437cf5"
    end
    on_intel do
      url "https://github.com/404missinglink/keys/releases/download/v0.1.5/keys_0.1.5_linux_amd64.tar.gz"
      sha256 "31dee78462b00e190c6f736a63245590d8463c8c6d4a981acc510288b5d9f104"
    end
  end

  def install
    bin.install "keys"
  end

  test do
    assert_match "keys create", shell_output("#{bin}/keys --help")
  end
end
