package gstructs

import (
	"fmt"
	"strings"
)

// accept both Amazon/Epic ("library") and GOG ("games") formats
type LibraryFile struct {
	Library []GameEntry `json:"library"`
	Games   []GameEntry `json:"games"`
}

type GameEntry struct {
	AppName       string          `json:"app_name"`
	Runner        string          `json:"runner"`
	Developer     string          `json:"developer"`
	Title         string          `json:"title"`
	CanRunOffline bool            `json:"canRunOffline"`
	IsInstalled   bool            `json:"is_installed"`
	InstallInfo   GameInstallInfo `json:"install"`
	ExtraInfo     ExtraGameInfo   `json:"extra"`
}

type GameInstallInfo struct {
	ExecutableName string `json:"executable"`
	InstallPath    string `json:"install_path"`
	InstallSize    string `json:"install_size"`
	IsDLC          bool   `json:"is_dlc"`
	Version        string `json:"version"`
	Platform       string `json:"platform"`
}

type ExtraGameInfo struct {
	About       GameAboutInfo `json:"about"`
	Genres      []string      `json:"genres"`
	ReleaseDate string        `json:"releaseDate"`
	StoreURL    string        `json:"storeUrl"`
}

type GameAboutInfo struct {
	ShortDescription string `json:"shortDescription"`
	Description      string `json:"description"`
}

func boolToYesNo(value bool) string {
	if value {
		return "Yes"
	}
	return "No"
}

func userFriendlyPlatform(platform string) string {
	switch platform {
	case "nile":
		return "Amazon"
	case "gog":
		return "GOG"
	default: // legendary
		return "Epic Games"
	}
}

func (g ExtraGameInfo) String() string {
	var lines []string

	if len(g.Genres) > 0 {
		lines = append(lines, fmt.Sprintf("    Genres:           %s", strings.Join(g.Genres, ", ")))
	}
	if g.ReleaseDate != "" {
		lines = append(lines, fmt.Sprintf("    Release Date:     %s", g.ReleaseDate))
	}
	if g.StoreURL != "" {
		lines = append(lines, fmt.Sprintf("    Store URL:        %s", g.StoreURL))
	}

	return strings.Join(lines, "\n")
}

func (g GameEntry) String() string {
	var lines []string

	lines = append(lines, fmt.Sprintf("%s:", g.Title))

	if g.Runner != "" {
		lines = append(lines, fmt.Sprintf("  Platform:        %s", userFriendlyPlatform(g.Runner)))
	}
	if g.Developer != "" {
		lines = append(lines, fmt.Sprintf("  Developer:       %s", g.Developer))
	}
	lines = append(lines,
		fmt.Sprintf("  Can Run Offline: %s", boolToYesNo(g.CanRunOffline)),
		fmt.Sprintf("  Is Installed:    %s", boolToYesNo(g.IsInstalled)),
	)
	if description := strings.TrimSpace(g.ExtraInfo.About.Description); description != "" {
		lines = append(lines, fmt.Sprintf("  Description:     %s", description))
	}
	if extra := g.ExtraInfo.String(); extra != "" {
		lines = append(lines, "  Extra Info:", extra)
	}

	return strings.Join(lines, "\n")
}
