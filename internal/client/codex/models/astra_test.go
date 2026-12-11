package models

import (
	"bytes"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	"testing"
)

func TestAstraCatalog(t *testing.T) {
	const id = "gpt-6.3-astra"
	for tier, models := range map[string][]*registry.ModelInfo{"free": registry.GetCodexFreeModels(), "plus": registry.GetCodexPlusModels(), "team": registry.GetCodexTeamModels(), "pro": registry.GetCodexProModels()} {
		count := 0
		for _, m := range models {
			if m.ID == id {
				count++
			}
		}
		want := 1
		if tier == "free" {
			want = 0
		}
		if count != want {
			t.Errorf("%s: got %d entries, want %d", tier, count, want)
		}
	}
	for _, v := range []string{"0.177.0", "0.177.1"} {
		resp := BuildResponseForClient([]map[string]any{{"id": id}}, func(string) []string { return []string{"codex"} }, false, v)
		rows := resp["models"].([]map[string]any)
		if len(rows) != 1 || rows[0]["slug"] != id || rows[0]["visibility"] != "list" || rows[0]["display_name"] != "GPT-6.3-Astra" {
			t.Fatalf("missing Astra for %s", v)
		}
		levels, err := MarshalCompact(rows[0]["supported_reasoning_levels"])
		if err != nil || bytes.Contains(levels, []byte("persistent")) != (v == "0.177.1") {
			t.Errorf("%s: %s (%v)", v, levels, err)
		}
	}
}
