package main

import (
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func linkHost(key, target string) error {
	name := filepath.Base(key)
	user, host, _ := strings.Cut(target, "@")
	word := regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*$`)
	port := ""
	if h, p, err := net.SplitHostPort(host); err == nil {
		n, err := strconv.ParseUint(p, 10, 16)
		if err != nil || n == 0 {
			return fmt.Errorf("port must be between 1 and 65535")
		}
		host, port = h, strconv.FormatUint(n, 10)
	}
	ip, _ := netip.ParseAddr(host)
	if !word.MatchString(name) || !word.MatchString(user) || (!word.MatchString(host) && (!ip.IsValid() || ip.Zone() != "")) {
		return fmt.Errorf("use a simple key name and user@host[:port]")
	}
	if err := regular(key); err != nil {
		return err
	}
	path := filepath.Join(filepath.Dir(key), "config")
	if err := regular(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	config := string(data)
	for _, line := range strings.Split(config, "\n") {
		fields := strings.Fields(strings.Replace(line, "=", " ", 1))
		if len(fields) > 1 && strings.EqualFold(fields[0], "Host") {
			for _, alias := range fields[1:] {
				if strings.EqualFold(strings.Trim(alias, `"`), name) {
					return fmt.Errorf("host %s already exists in %s", name, path)
				}
			}
		}
	}
	block := fmt.Sprintf("\nHost %s\n\tHostName %s\n\tUser %s\n\tIdentityFile ~/.ssh/%s\n\tIdentitiesOnly yes\n", name, host, user, name)
	settings := []string{"hostname " + host, "user " + user, "identityfile ~/.ssh/" + name, "identitiesonly yes"}
	if port != "" {
		block += "\tPort " + port + "\n"
		settings = append(settings, "port "+port)
	}
	// Check the effective settings before writing: earlier wildcard rules can win.
	cmd := exec.Command("ssh", "-G", "-F", "/dev/stdin", name)
	cmd.Stdin = strings.NewReader(config + block)
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("cannot validate SSH config: %w", err)
	}
	lines := strings.Split(string(out), "\n")
	for _, setting := range settings {
		if !slices.Contains(lines, setting) {
			return fmt.Errorf("existing SSH settings conflict with %s", setting)
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(block)
	return err
}
