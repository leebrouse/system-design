package links_test

import (
	"regexp"
	"testing"

	"shortlink/internal/links"
)

func TestGenerateCodeUsesEightBase62Characters(t *testing.T) {
	pattern := regexp.MustCompile(`^[0-9A-Za-z]{8}$`)
	seen := make(map[string]struct{}, 100)

	for range 100 {
		code, err := links.GenerateCode()
		if err != nil {
			t.Fatalf("GenerateCode() error = %v", err)
		}
		if !pattern.MatchString(code) {
			t.Fatalf("GenerateCode() = %q, want 8 Base62 characters", code)
		}
		if _, exists := seen[code]; exists {
			t.Fatalf("GenerateCode() returned duplicate code %q", code)
		}
		seen[code] = struct{}{}
	}
}

func TestValidateAliasRejectsReservedAndInvalidValues(t *testing.T) {
	tests := []struct {
		name  string
		alias string
		want  error
	}{
		{name: "reserved route", alias: "api", want: links.ErrReservedAlias},
		{name: "too short", alias: "abc", want: links.ErrInvalidAlias},
		{name: "unsafe character", alias: "launch/2026", want: links.ErrInvalidAlias},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := links.ValidateAlias(tt.alias); err != tt.want {
				t.Fatalf("ValidateAlias(%q) = %v, want %v", tt.alias, err, tt.want)
			}
		})
	}
}
