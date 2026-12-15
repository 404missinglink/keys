class Keys < Formula
  desc "Terminal SSH key manager backed by OpenSSH"
  homepage "https://github.com/404missinglink/keys"
  version "0.1.1"

  on_macos do
    on_arm do
      url "https://github.com/404missinglink/keys/releases/download/v0.1.1/keys_0.1.1_darwin_arm64.tar.gz"
      sha256 "819c70a8ddb12e130a90f755e60290e61fd7cfec27c69632ddb56dd4688382bd"
    end
    on_intel do
      url "https://github.com/404missinglink/keys/releases/download/v0.1.1/keys_0.1.1_darwin_amd64.tar.gz"
      sha256 "5d9ed79bb7c67c31b21ce5ced63d84d5bb0209410ab1c1700f2c0432e9c3ab00"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/404missinglink/keys/releases/download/v0.1.1/keys_0.1.1_linux_arm64.tar.gz"
      sha256 "256c2f589dab697a0f6b1684864ed58b5e8c8b16a1ad14a8659b8b63e96d80a8"
    end
    on_intel do
      url "https://github.com/404missinglink/keys/releases/download/v0.1.1/keys_0.1.1_linux_amd64.tar.gz"
      sha256 "549ec811bed19b947bbd900a1a5a24067c2c56e6dc1387316d351303d84f737c"
    end
  end

  def install
    bin.install "keys"
  end

  test do
    assert_match "keys create", shell_output("#{bin}/keys --help")
  end
end
