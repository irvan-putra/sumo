package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppName(t *testing.T) {
	for in, want := range map[string]string{"My App_1": "my-app-1", "--x--": "x", "ÅÄ": ""} {
		if got := AppName(in); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
}

func TestBaseDomain(t *testing.T) {
	c := &Config{Target: "root@10.0.0.9"}
	if d, _ := c.BaseDomain(); d != "10-0-0-9.sslip.io" {
		t.Error(d)
	}
	c = &Config{Target: "u@host.example.com", Domain: "apps.example.com"}
	if d, _ := c.BaseDomain(); d != "apps.example.com" {
		t.Error(d)
	}
	if _, err := (&Config{Target: "u@host.example.com"}).BaseDomain(); err == nil {
		t.Error("want error")
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	d := t.TempDir()
	c := &Config{Target: "root@10.0.0.9", SSHPort: 2222, Domain: "apps.example.com", Name: "demo", Port: 4000}
	if err := c.Save(d); err != nil {
		t.Fatal(err)
	}
	got, err := Load(d)
	if err != nil {
		t.Fatal(err)
	}
	if *got != *c {
		t.Errorf("loaded %+v, saved %+v", got, c)
	}
}

func TestLoadWithoutAConfigSaysWhatToRun(t *testing.T) {
	_, err := Load(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "sumo init") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoadRejectsBrokenJSON(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, FileName), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(d); err == nil {
		t.Fatal("want a JSON error")
	}
}

func TestLoadRejectsAConfigWithoutTarget(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, FileName), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(d)
	if err == nil || !strings.Contains(err.Error(), "no target") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoadReportsAnUnreadableConfig(t *testing.T) {
	d := t.TempDir()
	// sumo.json as a directory: reading it fails for a reason other than "absent".
	if err := os.Mkdir(filepath.Join(d, FileName), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(d); err == nil {
		t.Fatal("want the read error")
	}
}

func TestSaveReportsAnUnwritableFolder(t *testing.T) {
	if err := (&Config{Target: "u@h"}).Save(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("want the write error")
	}
}

func TestHost(t *testing.T) {
	if got := (&Config{Target: "u@host.example.com"}).Host(); got != "host.example.com" {
		t.Errorf("Host = %q", got)
	}
	if got := (&Config{Target: "host.example.com"}).Host(); got != "host.example.com" {
		t.Errorf("Host without a user = %q", got)
	}
}

func TestAppNameShortensLongNames(t *testing.T) {
	got := AppName(strings.Repeat("ab-", 30))
	if len(got) > 40 || strings.HasSuffix(got, "-") {
		t.Errorf("AppName = %q", got)
	}
}
