package config

import "testing"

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
