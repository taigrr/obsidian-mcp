package uri

import (
	"net/url"
	"strings"
	"testing"
)

func TestGenerateObsidianURI(t *testing.T) {
	tests := []struct {
		name      string
		vaultPath string
		notePath  string
		want      string
	}{
		{
			name:      "simple path",
			vaultPath: "/Users/test/vault",
			notePath:  "notes/test.md",
			want:      "obsidian:///Users/test/vault/notes/test",
		},
		{
			name:      "leading slash in note path",
			vaultPath: "/Users/test/vault",
			notePath:  "/notes/test.md",
			want:      "obsidian:///Users/test/vault/notes/test",
		},
		{
			name:      "path with spaces",
			vaultPath: "/Users/test/my vault",
			notePath:  "my notes/test file.md",
			want:      "obsidian:///Users/test/my%20vault/my%20notes/test%20file",
		},
		{
			name:      "path with special chars",
			vaultPath: "/Users/test/vault",
			notePath:  "notes/test (copy).md",
			want:      "obsidian:///Users/test/vault/notes/test%20%28copy%29",
		},
		{
			name:      "no md extension",
			vaultPath: "/Users/test/vault",
			notePath:  "notes/test.txt",
			want:      "obsidian:///Users/test/vault/notes/test.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GenerateObsidianURI(tt.vaultPath, tt.notePath)
			if got != tt.want {
				t.Errorf("GenerateObsidianURI() = %q, want %q", got, tt.want)
			}
		})
	}
}

// Reserved characters must remain part of the note path, not URI metadata.
func TestGenerateObsidianURIReservedCharacters(t *testing.T) {
	tests := []struct {
		name    string
		vault   string
		note    string
		encoded string
	}{
		{"fragment", "/vault", "notes/topic#section.md", "obsidian:///vault/notes/topic%23section"},
		{"query", "/vault", "notes/why?.md", "obsidian:///vault/notes/why%3F"},
		{"literal escape", "/vault", "notes/a%20b.md", "obsidian:///vault/notes/a%2520b"},
		{"unicode", "/vault", "日本語/café.md", "obsidian:///vault/%E6%97%A5%E6%9C%AC%E8%AA%9E/caf%C3%A9"},
		{"vault metadata", "/my#vault?100%", "note.md", "obsidian:///my%23vault%3F100%25/note"},
		{"embedded extension", "/vault.md", "archive.md/note.md.md", "obsidian:///vault.md/archive.md/note.md"},
		{"markdown extension", "/vault", "note.markdown", "obsidian:///vault/note.markdown"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := GenerateObsidianURI(test.vault, test.note)
			if got != test.encoded {
				t.Fatalf("GenerateObsidianURI() = %q, want %q", got, test.encoded)
			}
			parsed, err := url.Parse(got)
			if err != nil {
				t.Fatal(err)
			}
			if parsed.Scheme != "obsidian" || parsed.Host != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
				t.Fatalf("note path leaked into URI metadata: %+v", parsed)
			}
			wantPath := test.vault + "/" + strings.TrimSuffix(test.note, ".md")
			if parsed.Path != wantPath {
				t.Errorf("decoded path = %q, want %q", parsed.Path, wantPath)
			}
		})
	}
}
