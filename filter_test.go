package main

import (
	"reflect"
	"slices"
	"testing"

	"github.com/bennettbdev/pick-random-heroic-game/internal/gstructs"
)

func testGames() []gstructs.GameEntry {
	return []gstructs.GameEntry{
		{
			Title:         "Epic Installed Offline",
			Runner:        "legendary",
			IsInstalled:   true,
			CanRunOffline: true,
		},
		{
			Title:         "Epic Uninstalled Online DLC",
			Runner:        "legendary",
			IsInstalled:   false,
			CanRunOffline: false,
			InstallInfo:   gstructs.GameInstallInfo{IsDLC: true},
		},
		{
			Title:         "GOG Installed Online",
			Runner:        "gog",
			IsInstalled:   true,
			CanRunOffline: false,
		},
		{
			Title:         "GOG Uninstalled Offline",
			Runner:        "gog",
			IsInstalled:   false,
			CanRunOffline: true,
		},
		{
			Title:         "Amazon Installed Offline DLC",
			Runner:        "nile",
			IsInstalled:   true,
			CanRunOffline: true,
			InstallInfo:   gstructs.GameInstallInfo{IsDLC: true},
		},
		{
			Title:         "Amazon Uninstalled Online",
			Runner:        "nile",
			IsInstalled:   false,
			CanRunOffline: false,
		},
	}
}

func gameTitles(games []gstructs.GameEntry) []string {
	titles := make([]string, len(games))
	for i, game := range games {
		titles[i] = game.Title
	}
	return titles
}

func TestFilterGames(t *testing.T) {
	tests := []struct {
		name  string
		flags Flags
		want  []string
	}{
		{
			name:  "no filters exclude DLC",
			flags: Flags{},
			want: []string{
				"Epic Installed Offline",
				"GOG Installed Online",
				"GOG Uninstalled Offline",
				"Amazon Uninstalled Online",
			},
		},
		{
			name:  "include_dlc keeps DLC",
			flags: Flags{IncludeDLC: true},
			want: []string{
				"Epic Installed Offline",
				"Epic Uninstalled Online DLC",
				"GOG Installed Online",
				"GOG Uninstalled Offline",
				"Amazon Installed Offline DLC",
				"Amazon Uninstalled Online",
			},
		},
		{
			name:  "installed true",
			flags: Flags{Installed: OptionalBool{Value: new(true)}},
			want:  []string{"Epic Installed Offline", "GOG Installed Online"},
		},
		{
			name:  "installed false",
			flags: Flags{Installed: OptionalBool{Value: new(false)}},
			want:  []string{"GOG Uninstalled Offline", "Amazon Uninstalled Online"},
		},
		{
			name:  "installed true includes DLC when requested",
			flags: Flags{Installed: OptionalBool{Value: new(true)}, IncludeDLC: true},
			want:  []string{"Epic Installed Offline", "GOG Installed Online", "Amazon Installed Offline DLC"},
		},
		{
			name:  "playable offline true",
			flags: Flags{PlayableOffline: OptionalBool{Value: new(true)}},
			want:  []string{"Epic Installed Offline", "GOG Uninstalled Offline"},
		},
		{
			name:  "playable offline false",
			flags: Flags{PlayableOffline: OptionalBool{Value: new(false)}},
			want:  []string{"GOG Installed Online", "Amazon Uninstalled Online"},
		},
		{
			name:  "epic short name",
			flags: Flags{SourcePlatform: "e"},
			want:  []string{"Epic Installed Offline"},
		},
		{
			name:  "epic long name is case insensitive",
			flags: Flags{SourcePlatform: "EPIC"},
			want:  []string{"Epic Installed Offline"},
		},
		{
			name:  "gog",
			flags: Flags{SourcePlatform: "gog"},
			want:  []string{"GOG Installed Online", "GOG Uninstalled Offline"},
		},
		{
			name:  "amazon",
			flags: Flags{SourcePlatform: "amazon"},
			want:  []string{"Amazon Uninstalled Online"},
		},
		{
			name:  "amazon with DLC",
			flags: Flags{SourcePlatform: "amazon", IncludeDLC: true},
			want:  []string{"Amazon Installed Offline DLC", "Amazon Uninstalled Online"},
		},
		{
			name:  "any does not filter by platform",
			flags: Flags{SourcePlatform: "any"},
			want: []string{
				"Epic Installed Offline",
				"GOG Installed Online",
				"GOG Uninstalled Offline",
				"Amazon Uninstalled Online",
			},
		},
		{
			name: "combined filters",
			flags: Flags{
				Installed:       OptionalBool{Value: new(true)},
				PlayableOffline: OptionalBool{Value: new(true)},
				SourcePlatform:  "epic",
				IncludeDLC:      true,
			},
			want: []string{"Epic Installed Offline"},
		},
		{
			name: "no matching games",
			flags: Flags{
				Installed:       OptionalBool{Value: new(false)},
				PlayableOffline: OptionalBool{Value: new(true)},
				SourcePlatform:  "epic",
			},
			want: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := gameTitles(filterGames(testGames(), tt.flags))
			if !slices.Equal(got, tt.want) {
				t.Fatalf("filterGames() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterGamesDoesNotMutateInput(t *testing.T) {
	games := testGames()
	original := testGames()

	flags := Flags{
		Installed:      OptionalBool{Value: new(false)},
		SourcePlatform: "gog",
	}
	got := filterGames(games, flags)

	if !reflect.DeepEqual(games, original) {
		t.Fatalf("filterGames() mutated its input:\n got: %#v\nwant: %#v", games, original)
	}
	if want := []string{"GOG Uninstalled Offline"}; !slices.Equal(gameTitles(got), want) {
		t.Fatalf("filterGames() = %v, want %v", gameTitles(got), want)
	}
}
