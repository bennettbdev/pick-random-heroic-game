package main

import (
	"encoding/json/v2"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/bennettbdev/pick-random-heroic-game/internal/gstructs"
)

const (
	AmazonGamesLibPath string = "nile_library.json"
	EpicGamesLibPath   string = "legendary_library.json"
	GogGamesLibPath    string = "gog_library.json"
	BaseGameLibDir     string = "/heroic/store_cache/"
)

func getLibsDir() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}

	return filepath.Join(configDir, BaseGameLibDir)
}

func collectGameEntries() []gstructs.GameEntry {
	var unfilteredGames []gstructs.GameEntry

	libsDir := getLibsDir()

	// amazon lib

	amazonLibPath := filepath.Join(libsDir, AmazonGamesLibPath)
	f, err := os.Open(amazonLibPath)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	var aLib gstructs.GameLib
	if err := json.UnmarshalRead(f, &aLib); err != nil {
		log.Fatal(err)
	}

	unfilteredGames = append(unfilteredGames, aLib.Games...)

	// epic lib
	// yes i know there is code reuse. its fine for now.

	epicLibPath := filepath.Join(libsDir, EpicGamesLibPath)
	ef, err := os.Open(epicLibPath)
	if err != nil {
		log.Fatal(err)
	}
	defer ef.Close()

	var eLib gstructs.GameLib
	if err := json.UnmarshalRead(ef, &eLib); err != nil {
		log.Fatal(err)
	}

	unfilteredGames = append(unfilteredGames, eLib.Games...)

	// gog lib

	gogLibPath := filepath.Join(libsDir, GogGamesLibPath)
	gf, err := os.Open(gogLibPath)
	if err != nil {
		log.Fatal(err)
	}
	defer gf.Close()

	var gLib gstructs.GogLib
	if err := json.UnmarshalRead(gf, &gLib); err != nil {
		log.Fatal(err)
	}

	unfilteredGames = append(unfilteredGames, gLib.Games...)

	return unfilteredGames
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

type OptionalBool struct {
	Value *bool
}

func (o *OptionalBool) String() string {
	if o.Value == nil {
		return "nil"
	}
	return strconv.FormatBool(*o.Value)
}

func (o *OptionalBool) Set(s string) error {
	v, err := strconv.ParseBool(s)
	if err != nil {
		return err
	}
	o.Value = &v
	return nil
}

// IsBoolFlag allows the flag to be used without an explicit value (e.g., --playable_offline)
func (o *OptionalBool) IsBoolFlag() bool {
	return true
}

type Flags struct {
	Installed       OptionalBool
	PlayableOffline OptionalBool
	IncludeDLC      bool
	Detailed        bool
	Count           int
	SourcePlatform  string
}

func setupFlags() Flags {
	var chosenFlags Flags

	flag.Var(&chosenFlags.Installed, "installed", "Only return installed games (true) or uninstalled games (false).")
	flag.Var(&chosenFlags.PlayableOffline, "playable_offline", "Only return games that are playable offline (true) or not (false).")
	flag.BoolVar(&chosenFlags.IncludeDLC, "include_dlc", false, "Add DLC to possible game choices.")
	flag.BoolVar(&chosenFlags.Detailed, "detailed", false, "Include more details for each returned game.")
	flag.IntVar(&chosenFlags.Count, "count", 1, "How many random game entries to return.")
	flag.StringVar(&chosenFlags.SourcePlatform, "source_platform", "any", "Filter for a specific platform. Options are: epic|e, gog|g, amazon|a")

	flag.Parse()
	return chosenFlags
}

func filterGames(games []gstructs.GameEntry, flags Flags) []gstructs.GameEntry {
	var resultGames []gstructs.GameEntry = games

	if flags.Installed.Value != nil {
		if *flags.Installed.Value { // Only return installed games
			resultGames = slices.DeleteFunc(resultGames, func(g gstructs.GameEntry) bool { return !g.IsInstalled })
		} else { // Only not installe games
			resultGames = slices.DeleteFunc(resultGames, func(g gstructs.GameEntry) bool { return g.IsInstalled })
		}
	}

	if flags.PlayableOffline.Value != nil {
		if *flags.PlayableOffline.Value {
			resultGames = slices.DeleteFunc(resultGames, func(g gstructs.GameEntry) bool { return !g.CanRunOffline })
		} else {
			resultGames = slices.DeleteFunc(resultGames, func(g gstructs.GameEntry) bool { return g.CanRunOffline })
		}
	}

	if flags.IncludeDLC {
		resultGames = slices.DeleteFunc(resultGames, func(g gstructs.GameEntry) bool { return !g.InstallInfo.IsDLC })
	} else {
		resultGames = slices.DeleteFunc(resultGames, func(g gstructs.GameEntry) bool { return g.InstallInfo.IsDLC })
	}

	switch strings.ToLower(flags.SourcePlatform) {
	case "epic", "e":
		resultGames = slices.DeleteFunc(resultGames, func(g gstructs.GameEntry) bool { return g.Runner != "legendary" })
	case "gog", "g":
		resultGames = slices.DeleteFunc(resultGames, func(g gstructs.GameEntry) bool { return g.Runner != "gog" })
	case "amazon", "a":
		resultGames = slices.DeleteFunc(resultGames, func(g gstructs.GameEntry) bool { return g.Runner != "nile" })
	default:
		// Nothing
	}

	return resultGames
}

func main() {
	flags := setupFlags()
	unfilteredGames := collectGameEntries()

	if len(unfilteredGames) <= 0 {
		log.Fatal("No Games found.")
	}

	filteredGames := filterGames(unfilteredGames, flags)
	if len(filteredGames) <= 0 {
		fmt.Println("No games found with the given criteria.")
		return
	}

	resultGames := pickRandomItems(filteredGames, flags.Count)

	for _, game := range resultGames {
		if !flags.Detailed {
			fmt.Println(game.Title)
		} else {
			fmt.Println(game)
		}
	}
}
