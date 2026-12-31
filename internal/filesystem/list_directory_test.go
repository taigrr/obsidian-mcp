package filesystem

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/taigrr/obsidian-mcp/internal/pathfilter"
	"github.com/taigrr/obsidian-mcp/internal/types"
)

func TestListDirectoryFiltering(t *testing.T) {
	vault := t.TempDir()
	for _, directory := range []string{"notes", "notes/zebra", "notes/alpha"} {
		if err := os.MkdirAll(filepath.Join(vault, directory), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"notes/z.md", "notes/A.MD", "notes/b.markdown", "notes/c.txt", "notes/ignored.md", "notes/image.png", "notes/.DS_Store", "notes/Thumbs.db", "notes/alpha/nested.md"} {
		if err := os.WriteFile(filepath.Join(vault, name), []byte("content"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Even links to otherwise permitted notes and directories must not appear.
	for name, target := range map[string]string{"notes/link.md": "z.md", "notes/linkdir": "alpha"} {
		if err := os.Symlink(target, filepath.Join(vault, name)); err != nil {
			t.Fatal(err)
		}
	}
	filter := pathfilter.New(&types.PathFilterConfig{IgnoredPatterns: []string{"notes/ignored.md", "notes/zebra"}})
	service := New(vault, filter, nil)
	listing, err := service.ListDirectory("notes")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"A.MD", "b.markdown", "c.txt", "z.md"}; !reflect.DeepEqual(listing.Files, want) {
		t.Errorf("Files = %v, want %v", listing.Files, want)
	}
	if want := []string{"alpha"}; !reflect.DeepEqual(listing.Directories, want) {
		t.Errorf("Directories = %v, want %v", listing.Directories, want)
	}
}

func TestListDirectoryRootAliases(t *testing.T) {
	vault := t.TempDir()
	if err := os.WriteFile(filepath.Join(vault, "root.md"), []byte("root"), 0o644); err != nil {
		t.Fatal(err)
	}
	service := New(vault, nil, nil)
	for _, path := range []string{"", "."} {
		t.Run(path, func(t *testing.T) {
			listing, err := service.ListDirectory(path)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(listing.Files, []string{"root.md"}) || len(listing.Directories) != 0 {
				t.Fatalf("unexpected root listing: %+v", listing)
			}
		})
	}
}

func TestListDirectoryErrors(t *testing.T) {
	vault := t.TempDir()
	service := New(vault, nil, nil)
	if err := os.WriteFile(filepath.Join(vault, "file.md"), []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ name, path, message string }{
		{"missing", "missing", "directory not found: missing"},
		{"regular file", "file.md", "failed to list directory: file.md"},
		{"traversal", "../outside", "path traversal not allowed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			listing, err := service.ListDirectory(test.path)
			if err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("error = %v, want %q", err, test.message)
			}
			if len(listing.Files) != 0 || len(listing.Directories) != 0 {
				t.Fatalf("failed listing returned entries: %+v", listing)
			}
		})
	}
}

func TestListDirectoryEmpty(t *testing.T) {
	listing, err := New(t.TempDir(), nil, nil).ListDirectory("")
	if err != nil {
		t.Fatal(err)
	}
	if len(listing.Files) != 0 || len(listing.Directories) != 0 {
		t.Fatalf("empty directory returned entries: %+v", listing)
	}
}
