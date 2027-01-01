package library

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/yetone/magpie/internal/agent"
)

// ctxZCodeVersion is the version ZCode has written down for context-mode
// in its cli/plugins/installed_plugins.json, the record ctxPluginDirs
// reads for the plugin's folder: "" when there is no install or the file
// can't be read.
func ctxZCodeVersion(a *agent.Agent) string {
	raw, err := os.ReadFile(filepath.Join(a.Dir, "cli", "plugins", "installed_plugins.json"))
	if err != nil {
		return ""
	}
	var inst struct {
		Plugins []struct {
			ID      string `json:"id"`
			Version string `json:"version"`
		} `json:"plugins"`
	}
	if json.Unmarshal(raw, &inst) != nil {
		return ""
	}
	for _, p := range inst.Plugins {
		if p.ID == ctxPlugin {
			return p.Version
		}
	}
	return ""
}