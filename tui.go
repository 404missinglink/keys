package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
)

func stty(tty *os.File, args ...string) (string, error) {
	cmd := exec.Command("stty", args...)
	cmd.Stdin = tty
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

func terminalState() string {
	if os.Getenv("TERM") == "dumb" {
		return ""
	}
	if _, err := stty(os.Stdout, "-g"); err != nil {
		return ""
	}
	state, _ := stty(os.Stdin, "-g")
	return state
}

func agentKeys() map[string]bool {
	out, err := exec.Command("ssh-add", "-l").Output()
	if err != nil && len(out) == 0 {
		return nil
	}
	loaded := make(map[string]bool)
	for _, line := range strings.Split(string(out), "\n") {
		if fields := strings.Fields(line); len(fields) >= 2 {
			loaded[fields[1]] = true
		}
	}
	return loaded
}

func prompt(label string) string {
	fmt.Print(label)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimRight(line, "\r\n")
}

func menu(dir, state string) error {
	pos, focus, message := 0, "", ""
	for {
		keys, err := discover(dir)
		if err != nil {
			return err
		}
		for i, key := range keys {
			if key.name == focus {
				pos = i
			}
		}
		pos = min(pos, max(0, len(keys)-1))
		action, err := choose(keys, &pos, state, message)
		if err != nil || action == "" {
			return err
		}
		// Prompts and OpenSSH always run in the original terminal mode.
		args := []string{action}
		if action != "create" {
			args = append(args, keys[pos].name)
		}
		focus, message = "", ""
		if action == "link" {
			target := prompt("ssh " + keys[pos].name + " → user@host[:port] (blank cancels): ")
			if target == "" {
				continue
			}
			args = append(args, target)
		}
		if action == "create" || action == "rename" {
			focus = prompt("New name (blank cancels): ")
			if focus == "" {
				continue
			}
			args = append(args, focus)
			if action == "create" {
				if kind := prompt("Type [ed25519] (rsa, ecdsa, ed25519-sk, ecdsa-sk): "); kind != "" {
					args = append(args, "-t", kind)
				}
			}
		}
		if err := run(args); err != nil {
			focus = ""
			fmt.Println("keys:", err)
			prompt("Press Enter to return ")
		} else if action == "link" {
			message = "Ready: ssh " + keys[pos].name
		} else if action == "copy" {
			message = "Public key copied"
		}
	}
}

func choose(keys []identity, pos *int, state, message string) (string, error) {
	loaded := agentKeys()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGTSTP, syscall.SIGQUIT, syscall.SIGWINCH)
	defer signal.Stop(stop)
	if _, err := stty(os.Stdin, "-icanon", "-echo", "min", "1", "time", "0"); err != nil {
		return "", err
	}
	fmt.Print("\033[?1049h\033[?25l")
	defer func() {
		stty(os.Stdin, state)
		fmt.Print("\033[?25h\033[?1049l")
	}()
	rows, cols := 0, 0
	var input chan byte
	for {
		if rows == 0 {
			size, _ := stty(os.Stdin, "size")
			fmt.Sscan(size, &rows, &cols)
			if rows == 0 || cols == 0 {
				rows, cols = 24, 80
			}
		}
		width, page := max(6, min(36, cols-28)), max(1, rows-10)
		var screen strings.Builder
		fmt.Fprint(&screen, "\033[H\033[2J\n  \033[1mSSH keys\033[0m   ~/.ssh\n\n")
		if len(keys) == 0 {
			fmt.Fprintln(&screen, "  No keys yet. Press n to create one.")
		}
		start := *pos / page * page
		for i := start; i < min(start+page, len(keys)); i++ {
			k := keys[i]
			status := "unloaded"
			if loaded == nil {
				status = "no agent"
			} else if loaded[k.fingerprint] {
				status = "loaded"
			}
			if i == *pos {
				screen.WriteString("\033[7m")
			}
			fmt.Fprintf(&screen, "  %-*.*s  %-11s %s  \033[0m\n", width, width, k.name, k.kind, status)
		}
		fmt.Fprintf(&screen, "\n  %s\n\n  ↑/↓ move   enter inspect   c copy   l load/unload\n  n new   h link host   r rename   d delete   q quit", message)
		fmt.Print(screen.String())

		// Keep one read pending across resizes, never across OpenSSH prompts.
		if input == nil {
			input = make(chan byte, 1)
			go func() {
				var b [1]byte
				os.Stdin.Read(b[:])
				if b[0] == 27 { // Cursor keys use ESC [ A/B or ESC O A/B.
					os.Stdin.Read(b[:])
					if b[0] == '[' || b[0] == 'O' {
						os.Stdin.Read(b[:])
					}
				}
				input <- b[0]
			}()
		}
		var b byte
		select {
		case sig := <-stop:
			if sig == syscall.SIGWINCH {
				rows = 0
				continue
			}
			return "", nil
		case b = <-input:
			input = nil
		}
		message = ""
		if b == 'q' || b == 0 || b == 4 {
			return "", nil
		}
		if b == 'n' {
			return "create", nil
		}
		if len(keys) == 0 {
			continue
		}
		k := keys[*pos]
		switch b {
		case 'k', 'A':
			*pos = max(0, *pos-1)
		case 'j', 'B':
			*pos = min(len(keys)-1, *pos+1)
		case '\n', '\r':
			message = k.name + "  " + k.fingerprint
		case 'c':
			return "copy", nil
		case 'h':
			return "link", nil
		case 'l':
			if loaded[k.fingerprint] {
				return "unload", nil
			}
			return "load", nil
		case 'r':
			return "rename", nil
		case 'd':
			return "delete", nil
		}
	}
}
