package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode"
)

const usage = `keys                         Interactive manager (plain list when piped)
keys list                    List keys in ~/.ssh
keys create [name] [-t type] Generate a key pair
keys show [name]             Print the public key
keys copy [name]             Copy the public key to the clipboard
keys link name user@host[:port]  Configure 'ssh name' in ~/.ssh/config
keys load [name]             Add the private key to ssh-agent
keys unload [name]           Remove the key from ssh-agent
keys rename old new          Rename both files
keys delete name             Delete both local files after confirmation

Types: ed25519 (default), rsa, ecdsa, ed25519-sk, ecdsa-sk.
Use filenames without .pub. Default: id_ed25519 (id_<type> on create).
Interactive mode uses stty. Copy uses pbcopy (macOS), wl-copy (Wayland) or xclip (X11).`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "keys:", err)
		os.Exit(1)
	}
}

func validName(name string) bool {
	switch strings.ToLower(name) {
	case "", ".", "..", "config", "rc", "environment", "authorized_keys", "known_hosts":
		return false
	}
	return !strings.Contains(name, "/") && !strings.HasSuffix(strings.ToLower(name), ".pub") &&
		strings.IndexFunc(name, unicode.IsControl) == -1
}

func run(args []string) error {
	interactive := len(args) == 0
	action, kind := "list", "ed25519"
	if !interactive {
		action, args = args[0], args[1:]
	}
	if action == "help" || action == "-h" || action == "--help" || slices.Contains(args, "--help") {
		fmt.Println(usage)
		return nil
	}
	if action == "create" {
		if i := slices.Index(args, "-t"); i >= 0 {
			if i+1 == len(args) {
				return fmt.Errorf("missing key type after -t")
			}
			kind = args[i+1]
			args = slices.Delete(args, i, i+2)
		}
		switch kind {
		case "ed25519", "rsa", "ecdsa", "ed25519-sk", "ecdsa-sk":
		default:
			return fmt.Errorf("unsupported key type %q", kind)
		}
	}
	min, max := 0, 1
	switch action {
	case "list":
		max = 0
	case "rename", "link":
		min, max = 2, 2
	case "delete":
		min = 1
	}
	if len(args) < min || len(args) > max {
		return fmt.Errorf("usage: %s", usage)
	}
	for _, name := range args {
		if !validName(name) {
			return fmt.Errorf("invalid or reserved key name: %q", name)
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".ssh")
	name := "id_" + strings.ReplaceAll(kind, "-", "_")
	if len(args) > 0 {
		name = args[0]
	}
	key := filepath.Join(dir, name)
	var cmd *exec.Cmd
	var stdin io.Reader = os.Stdin
	switch action {
	case "list":
		if interactive {
			if state := terminalState(); state != "" {
				return menu(dir, state)
			}
		}
		keys, err := discover(dir)
		for _, k := range keys {
			fmt.Println(k.name)
		}
		return err
	case "create":
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		for _, path := range []string{key, key + ".pub"} {
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				return fmt.Errorf("refusing to overwrite %s", path)
			}
		}
		cmd = exec.Command("ssh-keygen", "-t", kind, "-f", key)
	case "link":
		return linkHost(key, args[1])
	case "load":
		cmd = exec.Command("ssh-add", key)
	case "unload":
		cmd = exec.Command("ssh-add", "-d", key+".pub")
	case "rename", "delete":
		return changePair(key, args)
	case "show", "copy":
		data, _, err := publicKey(key + ".pub")
		if os.IsNotExist(err) {
			if err := regular(key); err != nil {
				return err
			}
			cmd = exec.Command("ssh-keygen", "-y", "-f", key)
			cmd.Stderr = os.Stderr
			data, err = cmd.Output()
		}
		if err != nil {
			return err
		}
		switch {
		case action == "show":
			_, err := os.Stdout.Write(data)
			return err
		case runtime.GOOS == "darwin":
			cmd = exec.Command("pbcopy")
		case os.Getenv("WAYLAND_DISPLAY") != "":
			cmd = exec.Command("wl-copy")
		default:
			cmd = exec.Command("xclip", "-selection", "clipboard")
		}
		stdin = bytes.NewReader(data)
	default:
		return fmt.Errorf("usage: %s", usage)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

type identity struct{ name, kind, fingerprint string }

func discover(dir string) ([]identity, error) {
	files, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	var keys []identity
	seen := make(map[string]bool)
	for _, f := range files {
		name := strings.TrimSuffix(f.Name(), ".pub")
		if !f.Type().IsRegular() || !validName(name) || seen[name] {
			continue
		}
		if k, err := identify(filepath.Join(dir, f.Name()), nil); err == nil {
			k.name = name
			keys = append(keys, k)
			seen[name] = true
		} else if _, missing := err.(*exec.Error); missing {
			return nil, err
		}
	}
	return keys, nil
}

func identify(path string, input io.Reader) (identity, error) {
	cmd := exec.Command("ssh-keygen", "-lf", path)
	cmd.Stdin = input
	out, err := cmd.Output()
	if err != nil {
		return identity{}, err
	}
	fields := strings.Fields(string(out))
	if len(fields) < 3 || bytes.Count(out, []byte("\n")) != 1 {
		return identity{}, fmt.Errorf("expected one SSH key")
	}
	return identity{kind: strings.Trim(fields[len(fields)-1], "()"), fingerprint: fields[1]}, nil
}

func regular(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file: %s", path)
	}
	return nil
}

func publicKey(path string) ([]byte, string, error) {
	if err := regular(path); err != nil {
		return nil, "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	line := bytes.TrimSuffix(bytes.TrimSuffix(data, []byte("\n")), []byte("\r"))
	if bytes.ContainsAny(line, "\r\n\x00") {
		return nil, "", fmt.Errorf("expected one public key in %s", path)
	}
	k, err := identify("-", bytes.NewReader(data))
	if err != nil {
		return nil, "", fmt.Errorf("cannot validate %s: %w", path, err)
	}
	return data, k.fingerprint, nil
}

func changePair(key string, names []string) error {
	if err := regular(key); err != nil {
		return err
	}
	_, want, err := publicKey(key + ".pub")
	if err != nil {
		return err
	}
	// Without a neighboring .pub, ssh-keygen reads the embedded public key,
	// even for encrypted OpenSSH keys. The temporary link contains no key data.
	tmp, err := os.MkdirTemp("", "keys-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	link := filepath.Join(tmp, "key")
	if err := os.Symlink(key, link); err != nil {
		return err
	}
	got, err := identify(link, nil)
	if err != nil || got.fingerprint != want {
		return fmt.Errorf("cannot verify that %s and %s.pub match", key, key)
	}
	if len(names) == 1 {
		fmt.Fprintf(os.Stderr, "Delete %s and %s.pub? This won't unload the key or revoke remote access.\nType %s to confirm: ", key, key, names[0])
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil || strings.TrimRight(line, "\r\n") != names[0] {
			return fmt.Errorf("cancelled")
		}
	} else {
		// Unlike os.Rename, hard links never replace an existing destination.
		dest := filepath.Join(filepath.Dir(key), names[1])
		if err := os.Link(key, dest); err != nil {
			return err
		}
		if err := os.Link(key+".pub", dest+".pub"); err != nil {
			os.Remove(dest)
			return err
		}
	}
	if err := os.Remove(key + ".pub"); err != nil {
		return err
	}
	return os.Remove(key)
}
