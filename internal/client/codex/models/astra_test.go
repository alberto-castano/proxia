package models

import (
	"bytes"
	"fmt"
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

func TestAstraGatewayCatalogFitsCodex(t *testing.T) {
	templates, _, err := loadCodexClientModelTemplates()
	if err != nil {
		t.Fatal(err)
	}
	var models []map[string]any
	for id := range templates {
		models = append(models, map[string]any{"id": id})
	}
	for i := 0; i < 65; i++ {
		models = append(models, map[string]any{"id": fmt.Sprintf("provider-model-%d", i)})
	}
	resp := BuildResponseForClient(models, nil, false, "0.177.1")
	raw, err := MarshalCompact(resp)
	if err != nil || len(raw) > 1<<20 {
		t.Fatalf("catalog: %d bytes, %v", len(raw), err)
	}
	for _, entry := range resp["models"].([]map[string]any) {
		id := entry["slug"].(string)
		if original, ok := templates[id]; ok {
			got := entry["model_messages"].(map[string]any)["instructions_template"]
			if got != original["model_messages"].(map[string]any)["instructions_template"] {
				t.Errorf("changed template for %s", id)
			}
		}
	}
}
