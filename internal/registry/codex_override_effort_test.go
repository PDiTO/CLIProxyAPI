package registry

import (
	"testing"

	"github.com/MoeForge/moego/ojson"
)

func TestCodexOverrideEffortFollowsUpstreamTemplateBeforePlan(t *testing.T) {
	useCodexOverrideTestCatalogs(t)
	const id, like = "test-cloned-model", "gpt-6.2-sol"
	ApplyCodexModelOverrides([]CodexModelOverride{{ID: id, Like: like}}, false)

	// Only the clone's template changes. Its plan entry still comes from like.
	before := findStaticModel(GetCodexProModels(), id)
	if before == nil {
		t.Fatal("missing cloned plan model")
	}
	want := !before.SupportConfigurationUpdate
	doc := ojson.NewDoc(GetCodexClientModelsJSON())
	const path = `models.#(slug=="` + id + `").supports_reasoning_effort_updates`
	if err := doc.Set(path, want); err != nil {
		t.Fatal(err)
	}
	providers, err := codexCatalogUpdater.publish(doc.Bytes())
	if err != nil || len(providers) != 1 || providers[0] != "codex" {
		t.Fatalf("template change should refresh Codex registrations, got (%v, %v)", providers, err)
	}
	if after := findStaticModel(GetCodexProModels(), id); after == nil || after.SupportConfigurationUpdate != want {
		t.Fatalf("cloned plan model = %+v, want configuration update support %t", after, want)
	}
}
