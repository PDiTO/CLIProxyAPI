package diff

import (
	"fmt"
	"strings"
)

func appendCatalogProvidersChange(changes []string, oldProviders, newProviders string) []string {
	oldProviders = strings.TrimSpace(oldProviders)
	newProviders = strings.TrimSpace(newProviders)
	if oldProviders != newProviders {
		changes = append(changes, fmt.Sprintf("client.codex.catalog-providers: %q -> %q", oldProviders, newProviders))
	}
	return changes
}
