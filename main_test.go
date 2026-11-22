package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestLoadGameEntries(t *testing.T) {
	tests := []struct {
		name     string
		contents string
		skipFile bool
		want     []string
		wantErr  string
	}{
		{
			name:     "library format",
			contents: `{"library":[{"title":"Epic Game"}]}`,
			want:     []string{"Epic Game"},
		},
		{
			name:     "games format",
			contents: `{"games":[{"title":"GOG Game"}]}`,
			want:     []string{"GOG Game"},
		},
		{
			name:     "malformed JSON",
			contents: `{not json`,
			wantErr:  "could not parse",
		},
		{
			name:     "missing file",
			skipFile: true,
			wantErr:  "could not open",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "library.json")
			if !tt.skipFile {
				writeFile(t, path, tt.contents)
			}

			entries, err := loadGameEntries(path)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("loadGameEntries() = %v, want error containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("loadGameEntries() returned error: %v", err)
			}
			if got := gameTitles(entries); !slices.Equal(got, tt.want) {
				t.Fatalf("loadGameEntries() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCollectGameEntries(t *testing.T) {
	t.Run("reads all library formats", func(t *testing.T) {
		configDir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", configDir)
		libsDir := filepath.Join(configDir, BaseGameLibDir)

		writeFile(t, filepath.Join(libsDir, AmazonGamesLibPath), `{"library":[{"title":"Amazon Game"}]}`)
		writeFile(t, filepath.Join(libsDir, EpicGamesLibPath), `{"library":[{"title":"Epic Game"}]}`)
		writeFile(t, filepath.Join(libsDir, GogGamesLibPath), `{"games":[{"title":"GOG Game"}]}`)

		entries, err := collectGameEntries()
		if err != nil {
			t.Fatalf("collectGameEntries() returned error: %v", err)
		}

		want := []string{"Amazon Game", "Epic Game", "GOG Game"}
		if got := gameTitles(entries); !slices.Equal(got, want) {
			t.Fatalf("collectGameEntries() = %v, want %v", got, want)
		}
	})

	t.Run("reports where it looked", func(t *testing.T) {
		configDir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", configDir)

		_, err := collectGameEntries()
		if err == nil {
			t.Fatal("collectGameEntries() returned nil error with no libraries")
		}

		for _, want := range []string{"could not open", "Amazon Games library", filepath.Join(configDir, BaseGameLibDir)} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error = %q, want it to contain %q", err, want)
			}
		}
	})
}
