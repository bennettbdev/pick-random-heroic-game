package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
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

func (f Flags) validate() error {
	switch strings.ToLower(f.SourcePlatform) {
	case "any", "epic", "e", "gog", "g", "amazon", "a":
	default:
		return fmt.Errorf("invalid --source_platform %q: choose epic|e, gog|g, amazon|a", f.SourcePlatform)
	}
	return nil
}

func newFlagSet(name string, output io.Writer) (*flag.FlagSet, *Flags) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(output)

	chosenFlags := &Flags{}
	fs.Var(&chosenFlags.Installed, "installed", "Only return installed games (true) or uninstalled games (false).")
	fs.Var(&chosenFlags.PlayableOffline, "playable_offline", "Only return games that are playable offline (true) or not (false).")
	fs.BoolVar(&chosenFlags.IncludeDLC, "include_dlc", false, "Add DLC to possible game choices.")
	fs.BoolVar(&chosenFlags.Detailed, "detailed", false, "Include more details for each returned game.")
	fs.UintVar(&chosenFlags.Count, "count", 1, "How many random game entries to return.")
	fs.StringVar(&chosenFlags.SourcePlatform, "source_platform", "any", "Filter for a specific platform. Options are: epic|e, gog|g, amazon|a")

	return fs, chosenFlags
}

func setupFlags(args []string) (Flags, error) {
	fs, chosenFlags := newFlagSet("pick-random-heroic-game", io.Discard)

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "Usage: pick-random-heroic-game [options]")
			fs.SetOutput(os.Stderr)
			fs.PrintDefaults()
		}
		return Flags{}, err
	}

	if err := chosenFlags.validate(); err != nil {
		return Flags{}, err
	}

	return *chosenFlags, nil
}
