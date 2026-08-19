package tools

import (
	"sort"
	"testing"
)

func TestRegistryListsToolsInNameOrder(t *testing.T) {
	registry := NewRegistry(nil)
	names := registry.ListToolNames()
	if !sort.StringsAreSorted(names) {
		t.Fatalf("tool names are not sorted: %v", names)
	}

	tools := registry.GetTools()
	for i, tool := range tools {
		if tool.Name != names[i] {
			t.Fatalf("tool %d = %q, want %q", i, tool.Name, names[i])
		}
	}
}
