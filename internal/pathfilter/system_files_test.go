package pathfilter

import (
	"testing"

	"github.com/taigrr/obsidian-mcp/internal/types"
)

func TestSystemFilesIgnoredAtEveryDepth(t *testing.T) {
	filter := New(&types.PathFilterConfig{AllowedExtensions: []string{".db"}})
	for _, prefix := range []string{"", "notes/", "notes/archive/"} {
		for _, name := range []string{".DS_Store", "Thumbs.db"} {
			path := prefix + name
			t.Run(path, func(t *testing.T) {
				if filter.IsAllowed(path) {
					t.Errorf("system file %q is allowed", path)
				}
			})
		}
	}
	for _, path := range []string{"notes/.DS_Store.md", "notes/archive/Thumbs.db.md"} {
		if !filter.IsAllowed(path) {
			t.Errorf("ordinary note %q is blocked", path)
		}
	}
}
