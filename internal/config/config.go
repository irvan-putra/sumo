// Package config reads and writes the per-project sumo.json.
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const FileName = "sumo.json"

// Config is stored next to the project. It holds no secrets: the SSH login
// is whatever the user's ssh client already uses (key or password prompt).
type Config struct {
	Target  string `json:"target"`             // user@host of the Sumopod VPS
	SSHPort int    `json:"ssh_port,omitempty"` // default 22
	Domain  string `json:"domain,omitempty"`   // base domain; apps live at <name>.<domain>
	Name    string `json:"name,omitempty"`     // app name; default: folder name
	Port    int    `json:"port,omitempty"`     // port the app listens on; default 3000
}

func Load(dir string) (*Config, error) {
	b, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("no sumo.json here: run `sumo init user@host` first")
		}
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	if c.Target == "" {
		return nil, errors.New("sumo.json has no target")
	}
	return &c, nil
}

// Save writes sumo.json into dir. The file is created first and encoded
// straight into it, so an encoding error is returned to the caller instead of
// being a branch that can never run: every field here is a string or an int.
//
// It is created 0644, not by os.Create's 0666: a permissive umask would
// otherwise leave the config world-writable. Both the encode and the close are
// returned, the encode's first, because a disk that fills between the last
// Encode and the close is a write that never landed.
func (c *Config) Save(dir string) error {
	f, err := os.OpenFile(filepath.Join(dir, FileName), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return errors.Join(enc.Encode(c), f.Close())
}

var bad = regexp.MustCompile(`[^a-z0-9-]+`)

// AppName makes a DNS-safe, container-safe name.
func AppName(s string) string {
	s = strings.Trim(bad.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(s) > 40 {
		s = strings.Trim(s[:40], "-")
	}
	return s
}

// Host returns the host part of user@host.
func (c *Config) Host() string {
	if i := strings.LastIndex(c.Target, "@"); i >= 0 {
		return c.Target[i+1:]
	}
	return c.Target
}

var ipv4 = regexp.MustCompile(`^\d{1,3}(\.\d{1,3}){3}$`)

// BaseDomain returns the configured domain, or <ip-with-dashes>.sslip.io when
// the target is a plain IPv4 address. It errors for a hostname with no domain.
func (c *Config) BaseDomain() (string, error) {
	if c.Domain != "" {
		return c.Domain, nil
	}
	h := c.Host()
	if ipv4.MatchString(h) {
		return strings.ReplaceAll(h, ".", "-") + ".sslip.io", nil
	}
	return "", errors.New("target is not an IPv4 address: set a domain with `sumo init --domain example.com` (wildcard DNS to the VPS)")
}
