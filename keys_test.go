package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func sandbox(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SSH_AUTH_SOCK", "")
	t.Setenv("SSH_ASKPASS_REQUIRE", "force")
	t.Setenv("SSH_ASKPASS", "/usr/bin/true")
	return filepath.Join(home, ".ssh")
}

func get(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestNames(t *testing.T) {
	for _, name := range []string{"", ".", "..", "../escape", "/tmp/key", "config", "RC", "authorized_keys", "key.pub", "key\nHost *"} {
		if validName(name) {
			t.Errorf("unsafe name %q", name)
		}
	}
	for _, name := range []string{"id_ed25519", "a.b", "work @ café"} {
		if !validName(name) {
			t.Errorf("rejected %q", name)
		}
	}
}

func TestDefaultsAndOverrides(t *testing.T) {
	dir := sandbox(t)
	for _, tc := range []struct {
		name, kind string
		args       []string
	}{
		{"id_ed25519", "ED25519", nil},
		{"compat", "RSA", []string{"compat", "-t", "rsa"}},
		{"custom", "ECDSA", []string{"-t", "ecdsa", "custom"}},
	} {
		if err := run(append([]string{"create"}, tc.args...)); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, tc.name)
		k, err := identify(path+".pub", nil)
		if err != nil || k.kind != tc.kind || !strings.HasPrefix(k.fingerprint, "SHA256:") {
			t.Fatalf("unexpected ssh-keygen output: %+v, %v", k, err)
		}
		if st, err := os.Stat(path); err != nil || st.Mode().Perm()&0077 != 0 {
			t.Fatalf("private key permissions: %v %v", st, err)
		}
	}
	keys, err := discover(dir)
	if err != nil || len(keys) != 3 {
		t.Fatalf("discovery: %v, %v", keys, err)
	}
	for _, args := range [][]string{{"create"}, {"create", "-t"}, {"create", "-t", "dsa"}, {"delete"}, {"rename", "custom", "compat"}} {
		if run(args) == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestEncryptedPair(t *testing.T) {
	dir := sandbox(t)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one", "two"} {
		if err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "test-only", "-f", filepath.Join(dir, name)).Run(); err != nil {
			t.Fatal(err)
		}
	}
	pub := filepath.Join(dir, "one.pub")
	original := get(t, pub)
	if err := os.WriteFile(pub, get(t, filepath.Join(dir, "two.pub")), 0600); err != nil {
		t.Fatal(err)
	}
	if run([]string{"rename", "one", "new"}) == nil {
		t.Fatal("accepted mismatched pair")
	}
	if err := os.WriteFile(pub, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"rename", "one", "new"}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(original, get(t, filepath.Join(dir, "new.pub"))) {
		t.Fatal("rename changed public key")
	}
	if err := os.Symlink("new", pub); err != nil {
		t.Fatal(err)
	}
	if _, _, err := publicKey(pub); err == nil {
		t.Fatal("followed a public key symlink")
	}
}

func TestLinkContract(t *testing.T) {
	dir := sandbox(t)
	if err := run([]string{"create", "demo"}); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(dir, "config")
	prior := "Host other\n  User existing\n"
	if err := os.WriteFile(config, []byte(prior), 0600); err != nil {
		t.Fatal(err)
	}
	for _, dest := range []string{"a@*", "a@host:0", "a@host:65536", "no-user", "a@host\nProxyCommand bad"} {
		if run([]string{"link", "demo", dest}) == nil {
			t.Errorf("accepted %q", dest)
		}
	}
	if err := run([]string{"link", "demo", "user@host.example:2222"}); err != nil {
		t.Fatal(err)
	}
	if run([]string{"link", "demo", "other@host.example"}) == nil {
		t.Fatal("overwrote an existing alias")
	}
	want := prior + "\nHost demo\n\tHostName host.example\n\tUser user\n\tIdentityFile ~/.ssh/demo\n\tIdentitiesOnly yes\n\tPort 2222\n"
	if got := string(get(t, config)); got != want {
		t.Fatalf("config drift: %q", got)
	}
	out, err := exec.Command("ssh", "-G", "-F", config, "demo").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"user user", "hostname host.example", "port 2222", "identityfile ~/.ssh/demo", "identitiesonly yes"} {
		if !slices.Contains(strings.Split(string(out), "\n"), line) {
			t.Errorf("ssh -G missing %q", line)
		}
	}
}
