package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestStandIn is not a test. The tests below start it as a process of its own, with a
// token in its environment, the way the Xirp app runs.
func TestStandIn(t *testing.T) {
	if os.Getenv("STAND_IN") != "1" {
		t.Skip("only as a helper process")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	fmt.Println("port", port)
	time.Sleep(time.Minute) // the parent stops it earlier
}

// startStandIn returns the port that the process listens on. The name is on its command
// line, where pgrep looks.
func startStandIn(t *testing.T, name string, env ...string) string {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestStandIn$", "-test.v", "--", name)
	cmd.Env = append(os.Environ(), append(env, "STAND_IN=1")...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	for lines := bufio.NewScanner(out); lines.Scan(); {
		if port, ok := strings.CutPrefix(lines.Text(), "port "); ok {
			return port
		}
	}
	t.Fatal("the stand-in did not start")
	return ""
}

func portFile(t *testing.T, port string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.Mkdir(filepath.Join(home, ".chirp"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".chirp", "daemon-external.port"), []byte(port+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// The name has no Xirp in it, so only the port can lead to this process.
func TestDiscoverFindsTheTokenOfTheListener(t *testing.T) {
	const token = "0123456789abcdef0123456789abcdef"
	port := startStandIn(t, "daemon", "CHIRP_WS_TOKEN="+token)
	portFile(t, port)
	got, err := discover()
	if err != nil || got != (Creds{Port: port, Token: token}) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

// When nobody listens on the port yet, it looks at the processes of the app and takes the
// one that has this port in its environment.
func TestDiscoverFallsBackToTheProcessWithThePort(t *testing.T) {
	const token = "fedcba9876543210fedcba9876543210"
	startStandIn(t, "Xirp", "CHIRP_WS_TOKEN=00000000000000000000000000000000", "CHIRP_DAEMON_PORT=2")
	startStandIn(t, "Xirp", "CHIRP_WS_TOKEN="+token, "CHIRP_DAEMON_PORT=1")
	portFile(t, "1")
	got, err := discover()
	if err != nil || got != (Creds{Port: "1", Token: token}) {
		t.Fatalf("got %+v, %v", got, err)
	}
}
