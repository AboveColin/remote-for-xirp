package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// answerDiff asks for the diff of one file, from a daemon that sends this text.
func answerDiff(t *testing.T, diff string) map[string]any {
	t.Helper()
	newFakeDaemon(t, func(req map[string]any, send func(map[string]any)) {
		if req["type"] == "git:fileDiff" {
			send(map[string]any{"type": "git:fileDiff", "projectId": req["projectId"], "unifiedDiff": diff})
		}
	})
	seedSessions(map[string]any{"id": "s1", "projectId": "p1", "worktreePath": "/tmp/tree", "branch": "fix"})
	rec := httptest.NewRecorder()
	sessionFileDiff(rec, httptest.NewRequest("GET", "/api/sessions/s1/diff?path=main.go", nil), "s1")
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	return decode(t, rec)
}

func TestAShortDiffArrivesWhole(t *testing.T) {
	out := answerDiff(t, "@@ -1 +1 @@\n-old\n+new\n")
	if out["diff"] != "@@ -1 +1 @@\n-old\n+new\n" || out["truncated"] != false {
		t.Fatalf("got %v", out)
	}
}

func TestALongDiffEndsOnAWholeLine(t *testing.T) {
	line := "+" + strings.Repeat("x", 98) + "\n" // 100 bytes, so the cap falls exactly behind a line
	for name, diff := range map[string]string{
		"cut behind a line": strings.Repeat(line, 300),
		"cut inside a line": "@@\n" + strings.Repeat(line, 300),
	} {
		out := answerDiff(t, diff)
		got, _ := out["diff"].(string)
		if out["truncated"] != true {
			t.Errorf("%s: not marked as truncated", name)
		}
		if len(got) > diffTextCap || len(got) < diffTextCap-len(line) {
			t.Errorf("%s: %d bytes, want just under %d", name, len(got), diffTextCap)
		}
		if !strings.HasPrefix(diff, got+"\n") {
			t.Errorf("%s: it does not end on a whole line: %q", name, got[len(got)-20:])
		}
	}
}

func TestADiffOfOneLongLineIsCutAtTheCap(t *testing.T) {
	out := answerDiff(t, strings.Repeat("x", diffTextCap+500))
	if got, _ := out["diff"].(string); len(got) != diffTextCap || out["truncated"] != true {
		t.Fatalf("%d bytes, truncated %v", len(got), out["truncated"])
	}
}
