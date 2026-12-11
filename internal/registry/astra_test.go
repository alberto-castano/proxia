package registry

import "testing"

func TestAstraFallbackPreservesUpstream(t *testing.T) {
	native := &ModelInfo{ID: "gpt-6.3-astra", DisplayName: "Upstream"}
	catalog := &staticModelsJSON{CodexPro: []*ModelInfo{native}, CodexTeam: []*ModelInfo{{ID: "another-model"}}}
	for range 2 {
		if err := addAstraFallback(catalog); err != nil {
			t.Fatal(err)
		}
	}
	if len(catalog.CodexPro) != 1 || catalog.CodexPro[0] != native || len(catalog.CodexTeam) != 2 || catalog.CodexTeam[1].ID != native.ID || len(catalog.CodexPlus) != 0 {
		t.Fatal("catalog refresh replaced, duplicated or exposed a model in an empty tier")
	}
}
