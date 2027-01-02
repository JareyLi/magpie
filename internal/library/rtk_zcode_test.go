package library

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/testenv"
)

// fakeRTKZCode answers --version and gain only: ZCode's hook is written by
// magpie itself, since rtk has no zcode agent, so rtk init must never run.
const fakeRTKZCode = `#!/bin/sh
case "$1" in
--version) echo "rtk 1.4.0"; exit 0 ;;
gain) echo '{"summary":{}}'; exit 0 ;;
esac
echo "rtk init was run for ZCode: $*" >&2
exit 2
`

// TestRTKZCode: ZCode is listed in the RTK page and switched on/off there.
// rtk init has no --agent zcode, but ZCode's CLI config takes Claude Code's
// PreToolUse hook, so magpie writes `rtk hook claude` into
// ~/.zcode/cli/config.json (hooks.events.PreToolUse) itself, beside the
// hooks already there, and takes just that hook out on off.
func TestRTKZCode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake rtk is a shell script")
	}
	h := sandbox(t)
	bin := filepath.Join(h, "bin")
	testenv.Program(t, filepath.Join(bin, "rtk"), fakeRTKZCode)
	holdCLI(t, h, "zcode")
	t.Setenv("PATH", bin)
	cfg := filepath.Join(h, ".zcode", "cli", "config.json")
	write(t, cfg, `{
  "mcp": {"keep": true},
  "hooks": {
    "enabled": true,
    "events": {
      "PreToolUse": [
        {"matcher": "Read|Glob", "hooks": [{"type": "command", "command": "openviking hook"}]},
        {"matcher": "Bash", "hooks": [{"type": "command", "command": "echo mine", "timeout": 20}]}
      ],
      "UserPromptSubmit": [
        {"hooks": [{"type": "command", "command": "openviking prompt"}]}
      ]
    }
  }
}
`)
	row := func() *RTKAgent {
		for _, a := range ReadRTK().Agents {
			if a.ID == "zcode" {
				return &a
			}
		}
		return nil
	}
	if a := row(); a == nil || a.On || a.NoHook || a.Blocked != "" {
		t.Fatalf("ZCode row = %+v, want listed, off", a)
	}
	if _, err := SetRTK("zcode", true); err != nil {
		t.Fatal(err)
	}
	if a := row(); a == nil || !a.On {
		t.Fatalf("ZCode after on = %+v, want on", a)
	}
	raw, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("%s: %v", cfg, err)
	}
	hooks := got["hooks"].(map[string]any)
	events := hooks["events"].(map[string]any)
	pre := events["PreToolUse"].([]any)
	if len(pre) != 3 {
		t.Fatalf("PreToolUse has %d groups, want 3:\n%s", len(pre), raw)
	}
	if !strings.Contains(string(raw), filepath.Join(bin, "rtk")+" hook claude # rtk token compression") {
		t.Fatalf("rtk hook not written as the rtk path:\n%s", raw)
	}
	if got["mcp"] == nil || events["UserPromptSubmit"] == nil {
		t.Fatalf("the rest of the config wasn't kept:\n%s", raw)
	}
	if _, err := SetRTK("zcode", false); err != nil {
		t.Fatal(err)
	}
	if a := row(); a == nil || a.On {
		t.Fatalf("ZCode after off = %+v, want off", a)
	}
	var after, want map[string]any
	raw, _ = os.ReadFile(cfg)
	json.Unmarshal(raw, &after)
	json.Unmarshal([]byte(`{
  "mcp": {"keep": true},
  "hooks": {
    "enabled": true,
    "events": {
      "PreToolUse": [
        {"matcher": "Read|Glob", "hooks": [{"type": "command", "command": "openviking hook"}]},
        {"matcher": "Bash", "hooks": [{"type": "command", "command": "echo mine", "timeout": 20}]}
      ],
      "UserPromptSubmit": [
        {"hooks": [{"type": "command", "command": "openviking prompt"}]}
      ]
    }
  }
}`), &want)
	if !reflect.DeepEqual(after, want) {
		t.Fatalf("after off:\n%s\nwant %v", raw, want)
	}
}

// TestRTKZCodeFreshConfig: a minimal ZCode config (no hooks key yet) gets
// hooks on by itself, so the hook magpie writes actually runs.
func TestRTKZCodeFreshConfig(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake rtk is a shell script")
	}
	h := sandbox(t)
	bin := filepath.Join(h, "bin")
	testenv.Program(t, filepath.Join(bin, "rtk"), fakeRTKZCode)
	holdCLI(t, h, "zcode")
	t.Setenv("PATH", bin)
	cfg := filepath.Join(h, ".zcode", "cli", "config.json")
	write(t, cfg, `{"mcp":{}}`)
	if _, err := SetRTK("zcode", true); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Hooks struct {
			Enabled bool `json:"enabled"`
			Events  struct {
				PreToolUse []struct {
					Matcher string `json:"matcher"`
					Hooks   []struct {
						Type    string `json:"type"`
						Command string `json:"command"`
					} `json:"hooks"`
				} `json:"PreToolUse"`
			} `json:"events"`
		} `json:"hooks"`
	}
	raw, _ := os.ReadFile(cfg)
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("%s: %v\n%s", cfg, err, raw)
	}
	if !got.Hooks.Enabled || len(got.Hooks.Events.PreToolUse) != 1 {
		t.Fatalf("hooks not written:\n%s", raw)
	}
	g := got.Hooks.Events.PreToolUse[0]
	if g.Matcher != "Bash" || len(g.Hooks) != 1 || !strings.Contains(g.Hooks[0].Command, "hook claude # rtk token compression") {
		t.Fatalf("PreToolUse group = %+v", g)
	}
}
