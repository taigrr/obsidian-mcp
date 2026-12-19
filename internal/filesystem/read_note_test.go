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

func TestService_ReadNoteContent(t *testing.T) {
	tests := []struct {
		name        string
		raw         string
		body        string
		frontmatter map[string]any
	}{
		{name: "empty", frontmatter: map[string]any{}},
		{name: "plain text preserves whitespace", raw: "  first\r\n日本語 🎉\n\n", body: "  first\r\n日本語 🎉\n\n", frontmatter: map[string]any{}},
		{name: "frontmatter and body", raw: "---\ntitle: Notes\ncount: 2\n---\n\nBody\n", body: "\nBody\n", frontmatter: map[string]any{"title": "Notes", "count": 2}},
		{name: "frontmatter only", raw: "---\ntitle: Notes\n---", frontmatter: map[string]any{"title": "Notes"}},
		{name: "invalid YAML stays intact", raw: "---\ntitle: [\n---\nBody\n", body: "---\ntitle: [\n---\nBody\n", frontmatter: map[string]any{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			vault := t.TempDir()
			service := New(vault, nil, nil)
			notePath := filepath.Join(vault, "note.md")
			if err := os.WriteFile(notePath, []byte(test.raw), 0o600); err != nil {
				t.Fatal(err)
			}
			note, err := service.ReadNote("note.md")
			if err != nil {
				t.Fatal(err)
			}
			if note.Content != test.body || note.OriginalContent != test.raw || !reflect.DeepEqual(note.Frontmatter, test.frontmatter) {
				t.Fatalf("ReadNote() = %#v, want body %q, original %q, frontmatter %#v", note, test.body, test.raw, test.frontmatter)
			}
			after, err := os.ReadFile(notePath)
			if err != nil {
				t.Fatal(err)
			}
			if string(after) != test.raw {
				t.Fatalf("ReadNote modified file: %q", after)
			}
		})
	}
}

func TestService_ReadNoteErrors(t *testing.T) {
	vault := t.TempDir()
	service := New(vault, nil, nil)
	if err := os.Mkdir(filepath.Join(vault, "folder"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ path, message string }{
		{"missing.md", "file not found: missing.md"},
		{"folder", "cannot read directory as file: folder. Use list_directory tool instead"},
		{".git/config", "access denied: .git/config"},
		{"data.json", "access denied: data.json"},
		{"../outside.md", "path traversal not allowed: ../outside.md"},
	} {
		t.Run(test.path, func(t *testing.T) {
			note, err := service.ReadNote(test.path)
			if err == nil || err.Error() != test.message {
				t.Fatalf("ReadNote(%q) error = %v, want %q", test.path, err, test.message)
			}
			if !reflect.DeepEqual(note, types.ParsedNote{}) {
				t.Fatalf("failed read returned data: %#v", note)
			}
		})
	}
}

func TestService_ReadNoteCustomFilter(t *testing.T) {
	vault := t.TempDir()
	filter := pathfilter.New(&types.PathFilterConfig{IgnoredPatterns: []string{"private/**"}, AllowedExtensions: []string{".canvas"}})
	service := New(vault, filter, nil)
	for _, notePath := range []string{"private/secret.md", "board.canvas", "public.md"} {
		fullPath := filepath.Join(vault, notePath)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte("content\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	note, err := service.ReadNote("private/secret.md")
	if err == nil || !strings.Contains(err.Error(), "access denied") || !reflect.DeepEqual(note, types.ParsedNote{}) {
		t.Fatalf("ignored note read = %#v, %v", note, err)
	}
	for _, notePath := range []string{"board.canvas", "public.md"} {
		note, err := service.ReadNote(notePath)
		if err != nil || note.Content != "content\n" {
			t.Fatalf("ReadNote(%q) = %#v, %v", notePath, note, err)
		}
	}
}
