package links_test

import (
	"testing"

	"shortlink/internal/links"
)

func TestURLPolicyValidatesRedirectTargets(t *testing.T) {
	tests := []struct {
		name    string
		policy  links.URLPolicy
		rawURL  string
		wantErr error
	}{
		{
			name:   "allows https",
			policy: links.URLPolicy{SelfHost: "sho.rt"},
			rawURL: "https://example.com/campaign?source=poster",
		},
		{
			name:    "rejects javascript",
			policy:  links.URLPolicy{SelfHost: "sho.rt"},
			rawURL:  "javascript:alert(1)",
			wantErr: links.ErrUnsupportedScheme,
		},
		{
			name:    "rejects credentials",
			policy:  links.URLPolicy{SelfHost: "sho.rt"},
			rawURL:  "https://user:pass@example.com/",
			wantErr: links.ErrCredentialsInURL,
		},
		{
			name:    "rejects self reference",
			policy:  links.URLPolicy{SelfHost: "sho.rt"},
			rawURL:  "https://sho.rt/abc12345",
			wantErr: links.ErrSelfReference,
		},
		{
			name:    "rejects loopback by default",
			policy:  links.URLPolicy{SelfHost: "sho.rt"},
			rawURL:  "http://127.0.0.1:8081/health",
			wantErr: links.ErrPrivateAddress,
		},
		{
			name:   "allows loopback when explicitly enabled",
			policy: links.URLPolicy{SelfHost: "sho.rt", AllowPrivate: true},
			rawURL: "http://127.0.0.1:8081/health",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.policy.Validate(tt.rawURL)
			if err != tt.wantErr {
				t.Fatalf("Validate(%q) error = %v, want %v", tt.rawURL, err, tt.wantErr)
			}
		})
	}
}
