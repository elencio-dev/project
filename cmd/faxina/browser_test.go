package main

import (
	"errors"
	"reflect"
	"testing"
)

func lookPathOnly(available ...string) func(string) (string, error) {
	return func(name string) (string, error) {
		for _, a := range available {
			if a == name {
				return "/bin/" + name, nil
			}
		}
		return "", errors.New("não encontrado")
	}
}

func TestBrowserCommand(t *testing.T) {
	const url = "http://127.0.0.1:1/?t=x"
	cases := []struct {
		name string
		env  browserEnv
		want []string
	}{
		{"wsl com wslview", browserEnv{"linux", true, lookPathOnly("wslview", "rundll32.exe")}, []string{"/bin/wslview", url}},
		{"wsl sem wslview", browserEnv{"linux", true, lookPathOnly("rundll32.exe", "xdg-open")}, []string{"/bin/rundll32.exe", "url.dll,FileProtocolHandler", url}},
		{"linux", browserEnv{"linux", false, lookPathOnly("xdg-open", "explorer.exe")}, []string{"/bin/xdg-open", url}},
		{"macos", browserEnv{"darwin", false, lookPathOnly("open")}, []string{"/bin/open", url}},
	}
	for _, c := range cases {
		got, err := browserCommand(c.env, url)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v %v, queria %v", c.name, got, err, c.want)
		}
	}
	if _, err := browserCommand(browserEnv{"linux", false, lookPathOnly()}, url); err == nil {
		t.Error("sem nenhum programa devia falhar")
	}
}
