package main

import (
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"

	"github.com/bennettbdev/pick-random-heroic-game/internal/gstructs"
)

const (
	AmazonGamesLibPath string = "nile_library.json"
	EpicGamesLibPath   string = "legendary_library.json"
	GogGamesLibPath    string = "gog_library.json"
	BaseGameLibDir     string = "/heroic/store_cache/"
)

func getLibsDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(configDir, BaseGameLibDir), nil
}

func loadGameEntries(path string) ([]gstructs.GameEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not open %q: %w", path, err)
	}
	defer f.Close()

	var lib gstructs.LibraryFile
	if err := json.UnmarshalRead(f, &lib); err != nil {
		return nil, fmt.Errorf("could not parse %q: %w", path, err)
	}

	return append(lib.Library, lib.Games...), nil
}

func collectGameEntries() ([]gstructs.GameEntry, error) {
	libsDir, err := getLibsDir()
	if err != nil {
		return nil, fmt.Errorf("could not locate the user config directory: %w", err)
	}

	sources := []struct {
		platform string
		filename string
	}{
		{"Amazon Games", AmazonGamesLibPath},
		{"Epic Games", EpicGamesLibPath},
		{"GOG", GogGamesLibPath},
	}

	var games []gstructs.GameEntry
	for _, source := range sources {
		entries, err := loadGameEntries(filepath.Join(libsDir, source.filename))
		if err != nil {
			return nil, fmt.Errorf("%s library: %w", source.platform, err)
		}
		games = append(games, entries...)
	}

	return games, nil
}

// pickRandomItems randomly chooses the specified number of items from the input slice and returns the randomized slice of items. No duplicates allowed.
//
// Example usage:
//
//	fruits := []string{"apple", "pear", "banana", "mango"}
//	pairOfRandomFruits := pickRandomItems(fruits, 2)
//	fmt.Println(pairOfRandomFruits) // Outputs something like: "[mango apple]"
func pickRandomItems[T any](items []T, x int) []T {
	if x >= len(items) {
		return slices.Clone(items)
	}

	result := make([]T, 0, x)
	seen := make(map[int]struct{}, x)

	for len(result) < x {
		idx := rand.IntN(len(items))
		if _, exists := seen[idx]; !exists {
			seen[idx] = struct{}{}
			result = append(result, items[idx])
		}
	}
	return result
}

func main() {
	flags, err := setupFlags(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintln(os.Stderr, "Run 'pick-random-heroic-game -h' for usage.")
		os.Exit(1)
	}

	unfilteredGames, err := collectGameEntries()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintln(os.Stderr, "Check that Heroic Games Launcher has been opened at least once.")
		os.Exit(1)
	}

	if len(unfilteredGames) <= 0 {
		fmt.Fprintln(os.Stderr, "Error: no games found in your Heroic libraries.")
		os.Exit(1)
	}

	filteredGames := filterGames(unfilteredGames, flags)
	if len(filteredGames) <= 0 {
		fmt.Println("No games found with the given criteria.")
		return
	}

	resultGames := pickRandomItems(filteredGames, int(flags.Count))

	for _, game := range resultGames {
		if !flags.Detailed {
			fmt.Println(game.Title)
		} else {
			fmt.Println(game)
		}
	}
}
