package main

import (
	"io"
	"strings"
	"testing"
)

func TestOptionalBool(t *testing.T) {
	var opt OptionalBool

	if got := opt.String(); got != "nil" {
		t.Fatalf("String() = %q, want %q", got, "nil")
	}

	if err := opt.Set("true"); err != nil {
		t.Fatalf("Set(true) returned error: %v", err)
	}
	if opt.Value == nil || !*opt.Value {
		t.Fatalf("Set(true) did not store true")
	}
	if got := opt.String(); got != "true" {
		t.Fatalf("String() = %q, want %q", got, "true")
	}

	if err := opt.Set("0"); err != nil {
		t.Fatalf("Set(0) returned error: %v", err)
	}
	if opt.Value == nil || *opt.Value {
		t.Fatalf("Set(0) did not store false")
	}

	if err := opt.Set("maybe"); err == nil || err.Error() != "invalid boolean syntax" {
		t.Fatalf("Set(maybe) = %v, want %q", err, "invalid boolean syntax")
	}

	if !opt.IsBoolFlag() {
		t.Fatalf("IsBoolFlag() = false, want true")
	}
}

func TestFlagDefaults(t *testing.T) {
	fs, flags := newFlagSet("test", io.Discard)
	if err := fs.Parse(nil); err != nil {
		t.Fatalf("Parse() returned error: %v", err)
	}

	if flags.Installed.Value != nil {
		t.Fatalf("Installed = %v, want nil", *flags.Installed.Value)
	}
	if flags.PlayableOffline.Value != nil {
		t.Fatalf("PlayableOffline = %v, want nil", *flags.PlayableOffline.Value)
	}
	if flags.IncludeDLC {
		t.Fatalf("IncludeDLC = true, want false")
	}
	if flags.Detailed {
		t.Fatalf("Detailed = true, want false")
	}
	if flags.Count != 1 {
		t.Fatalf("Count = %d, want 1", flags.Count)
	}
	if flags.SourcePlatform != "any" {
		t.Fatalf("SourcePlatform = %q, want %q", flags.SourcePlatform, "any")
	}
}

func TestFlagParsing(t *testing.T) {
	fs, flags := newFlagSet("test", io.Discard)
	args := []string{
		"--installed",
		"--playable_offline=false",
		"--include_dlc",
		"--detailed",
		"--count", "3",
		"--source_platform", "gog",
	}
	if err := fs.Parse(args); err != nil {
		t.Fatalf("Parse() returned error: %v", err)
	}

	if flags.Installed.Value == nil || !*flags.Installed.Value {
		t.Fatalf("Installed = %v, want true", flags.Installed.Value)
	}
	if flags.PlayableOffline.Value == nil || *flags.PlayableOffline.Value {
		t.Fatalf("PlayableOffline = %v, want false", flags.PlayableOffline.Value)
	}
	if !flags.IncludeDLC {
		t.Fatalf("IncludeDLC = false, want true")
	}
	if !flags.Detailed {
		t.Fatalf("Detailed = false, want true")
	}
	if flags.Count != 3 {
		t.Fatalf("Count = %d, want 3", flags.Count)
	}
	if flags.SourcePlatform != "gog" {
		t.Fatalf("SourcePlatform = %q, want %q", flags.SourcePlatform, "gog")
	}
}

func TestFlagParseErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"invalid boolean", []string{"--installed=maybe"}, "invalid boolean syntax"},
		{"invalid count", []string{"--count=abc"}, "invalid value"},
		{"negative count", []string{"--count=-1"}, "invalid value"},
		{"unknown flag", []string{"--unknown"}, "flag provided but not defined"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs, _ := newFlagSet("test", io.Discard)
			err := fs.Parse(tt.args)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Parse(%v) = %v, want error containing %q", tt.args, err, tt.want)
			}
		})
	}
}

func TestFlagsValidate(t *testing.T) {
	tests := []struct {
		name    string
		flags   Flags
		wantErr string
	}{
		{"defaults", Flags{SourcePlatform: "any", Count: 1}, ""},
		{"epic alias", Flags{SourcePlatform: "e", Count: 1}, ""},
		{"gog alias", Flags{SourcePlatform: "g", Count: 1}, ""},
		{"amazon alias", Flags{SourcePlatform: "a", Count: 1}, ""},
		{"platform is case insensitive", Flags{SourcePlatform: "EPIC", Count: 1}, ""},
		{"unknown platform", Flags{SourcePlatform: "steam", Count: 1}, "invalid --source_platform"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.flags.validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("validate() returned error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("validate() = %v, want error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestSetupFlags(t *testing.T) {
	flags, err := setupFlags([]string{"--count", "2", "--source_platform", "epic"})
	if err != nil {
		t.Fatalf("setupFlags() returned error: %v", err)
	}
	if flags.Count != 2 || flags.SourcePlatform != "epic" {
		t.Fatalf("setupFlags() = %+v, want count 2 and source epic", flags)
	}

	if _, err := setupFlags([]string{"--source_platform", "steam"}); err == nil ||
		!strings.Contains(err.Error(), "invalid --source_platform") {
		t.Fatalf("setupFlags(steam) = %v, want invalid platform error", err)
	}
}
