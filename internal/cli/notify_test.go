package cli

import (
	"errors"
	"strings"
	"testing"
)

func TestNotifyCmd(t *testing.T) {
	none := func(string) (string, error) { return "", errors.New("no") }
	has := func(string) (string, error) { return "/usr/bin/notify-send", nil }
	if c, err := notifyCmd("windows", env(), none); err != nil || c[0] != "powershell.exe" || !strings.Contains(c[4], "$env:BFLOW_BODY") {
		t.Errorf("windows: %v %v", c, err)
	}
	if c, err := notifyCmd("darwin", env(), none); err != nil || c[0] != "osascript" {
		t.Errorf("darwin: %v %v", c, err)
	}
	if c, err := notifyCmd("linux", env("DISPLAY", ":0"), has); err != nil || !strings.Contains(c[2], "notify-send") {
		t.Errorf("linux: %v %v", c, err)
	}
	for name, c := range map[string]struct {
		goos string
		env  []string
		look func(string) (string, error)
	}{
		"CI":              {"windows", []string{"CI", "true"}, none},
		"SSH":             {"darwin", []string{"SSH_CONNECTION", "x"}, none},
		"sin DISPLAY":     {"linux", nil, has},
		"sin notify-send": {"linux", []string{"DISPLAY", ":0"}, none},
	} {
		if _, err := notifyCmd(c.goos, env(c.env...), c.look); !errors.Is(err, errNoDesktop) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
