package main

import "testing"

// The outputs are those of macOS 26, from the commands that service.go and interfaces.go run.

func TestHolderFrom(t *testing.T) {
	for name, c := range map[string]struct{ lsof, want string }{
		"one listener":         {"p67997\ncxirp-remote\nf10\n", "xirp-remote (pid 67997)"},
		"a name with a space":  {"p412\ncGoogle Chrome\nf33\n", "Google Chrome (pid 412)"},
		"nobody is listening":  {"", ""},
		"a line without a pid": {"cxirp-remote\n", ""},
	} {
		if got := holderFrom(c.lsof); got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestPIDFrom(t *testing.T) {
	running := "gui/501/dev.xirp.remote = {\n\tactive count = 1\n\tstate = running\n\n\tprogram = /Users/x/.local/bin/xirp-remote\n\tpid = 67997\n\tlast exit code = 0\n}"
	for name, c := range map[string]struct{ printed, want string }{
		"running":                            {running, "67997"},
		"not running":                        {"gui/501/dev.xirp.remote = {\n\tstate = not running\n}", ""},
		"another field with pid in its name": {"\tlast pid = 12\n\tpid = 34\n", "34"},
		"nothing":                            {"", ""},
	} {
		if got := pidFrom(c.printed); got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestInterfaceFrom(t *testing.T) {
	route := "   route to: default\ndestination: default\n       mask: default\n    gateway: 192.168.1.1\n  interface: en0\n      flags: <UP,GATEWAY,DONE,STATIC,PRCLONING,GLOBAL>\n"
	for name, c := range map[string]struct{ route, want string }{
		"Wi-Fi":     {route, "en0"},
		"a tunnel":  {"  interface: utun4\n", "utun4"},
		"no route":  {"route: writing to routing socket: not in table\n", ""},
		"no answer": {"", ""},
	} {
		if got := interfaceFrom(c.route); got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}
