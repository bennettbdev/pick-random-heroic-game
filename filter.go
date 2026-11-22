package main

import (
	"slices"
	"strings"

	"github.com/bennettbdev/pick-random-heroic-game/internal/gstructs"
)

func filterGames(games []gstructs.GameEntry, flags Flags) []gstructs.GameEntry {
	var resultGames []gstructs.GameEntry = games

	if flags.Installed.Value != nil {
		if *flags.Installed.Value { // Only return installed games
			resultGames = slices.DeleteFunc(resultGames, func(g gstructs.GameEntry) bool { return !g.IsInstalled })
		} else { // Only not installed games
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
		// No filtering
	}

	return resultGames
}
