package main

import (
	"errors"
	"flag"
	"strconv"
)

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
		return errors.New("invalid boolean syntax")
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
	Count           uint
	SourcePlatform  string
}

func setupFlags() Flags {
	var chosenFlags Flags

	flag.Var(&chosenFlags.Installed, "installed", "Only return installed games (true) or uninstalled games (false).")
	flag.Var(&chosenFlags.PlayableOffline, "playable_offline", "Only return games that are playable offline (true) or not (false).")
	flag.BoolVar(&chosenFlags.IncludeDLC, "include_dlc", false, "Add DLC to possible game choices.")
	flag.BoolVar(&chosenFlags.Detailed, "detailed", false, "Include more details for each returned game.")
	flag.UintVar(&chosenFlags.Count, "count", 1, "How many random game entries to return.")
	flag.StringVar(&chosenFlags.SourcePlatform, "source_platform", "any", "Filter for a specific platform. Options are: epic|e, gog|g, amazon|a")

	flag.Parse()
	return chosenFlags
}
