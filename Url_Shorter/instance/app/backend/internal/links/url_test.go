package links_test

import (
	"context"
	"net"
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
			policy: links.URLPolicy{SelfHost: "sho.rt", LookupIP: publicLookup},
			rawURL: "https://example.com/campaign?source=poster",
		},
		{
			name:    "rejects javascript",
			policy:  links.URLPolicy{SelfHost: "sho.rt", LookupIP: publicLookup},
			rawURL:  "javascript:alert(1)",
			wantErr: links.ErrUnsupportedScheme,
		},
		{
			name:    "rejects credentials",
			policy:  links.URLPolicy{SelfHost: "sho.rt", LookupIP: publicLookup},
			rawURL:  "https://user:pass@example.com/",
			wantErr: links.ErrCredentialsInURL,
		},
		{
			name:    "rejects self reference",
			policy:  links.URLPolicy{SelfHost: "sho.rt", LookupIP: publicLookup},
			rawURL:  "https://sho.rt/abc12345",
			wantErr: links.ErrSelfReference,
		},
		{
			name:    "rejects loopback by default",
			policy:  links.URLPolicy{SelfHost: "sho.rt", LookupIP: publicLookup},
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

func TestURLPolicyRejectsHostsResolvingToPrivateOrUnavailableAddresses(t *testing.T) {
	tests := []struct {
		name    string
		host    string
		lookup  func(context.Context, string) ([]net.IP, error)
		wantErr error
	}{
		{
			name: "hostname resolves private",
			host: "https://internal.example/path",
			lookup: func(context.Context, string) ([]net.IP, error) {
				return []net.IP{net.ParseIP("10.0.0.8")}, nil
			},
			wantErr: links.ErrPrivateAddress,
		},
		{
			name: "alternate loopback notation",
			host: "http://127.1/health",
			lookup: func(context.Context, string) ([]net.IP, error) {
				return []net.IP{net.ParseIP("127.0.0.1")}, nil
			},
			wantErr: links.ErrPrivateAddress,
		},
		{
			name: "unresolvable host",
			host: "https://does-not-resolve.example/path",
			lookup: func(context.Context, string) ([]net.IP, error) {
				return nil, context.DeadlineExceeded
			},
			wantErr: links.ErrUnresolvableHost,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy := links.URLPolicy{SelfHost: "sho.rt", LookupIP: tt.lookup}
			_, err := policy.Validate(tt.host)
			if err != tt.wantErr {
				t.Fatalf("Validate(%q) error = %v, want %v", tt.host, err, tt.wantErr)
			}
		})
	}
}

func publicLookup(context.Context, string) ([]net.IP, error) {
	return []net.IP{net.ParseIP("93.184.216.34")}, nil
}
