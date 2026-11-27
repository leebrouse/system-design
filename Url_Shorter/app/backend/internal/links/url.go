package links

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strings"
	"time"
)

const maxURLLength = 4096

var (
	ErrInvalidURL        = errors.New("target must be a valid absolute URL")
	ErrUnsupportedScheme = errors.New("target must use http or https")
	ErrCredentialsInURL  = errors.New("target must not contain credentials")
	ErrSelfReference     = errors.New("target must not point to the short-link service")
	ErrPrivateAddress    = errors.New("target must not point to a private address")
	ErrUnresolvableHost  = errors.New("target host could not be resolved")
	ErrURLTooLong        = errors.New("target URL is too long")
)

type URLPolicy struct {
	SelfHost     string
	AllowPrivate bool
	LookupIP     func(context.Context, string) ([]net.IP, error)
}

func (p URLPolicy) Validate(rawURL string) (string, error) {
	return p.ValidateContext(context.Background(), rawURL)
}

func (p URLPolicy) ValidateContext(ctx context.Context, rawURL string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", ErrInvalidURL
	}
	if len(rawURL) > maxURLLength {
		return "", ErrURLTooLong
	}

	target, err := url.Parse(rawURL)
	if err != nil {
		return "", ErrInvalidURL
	}
	switch strings.ToLower(target.Scheme) {
	case "http", "https":
	default:
		return "", ErrUnsupportedScheme
	}
	if !target.IsAbs() || target.Hostname() == "" {
		return "", ErrInvalidURL
	}
	if target.User != nil {
		return "", ErrCredentialsInURL
	}
	if p.SelfHost != "" && strings.EqualFold(target.Hostname(), p.SelfHost) {
		return "", ErrSelfReference
	}
	if !p.AllowPrivate {
		private, err := p.hostIsPrivate(ctx, target.Hostname())
		if err != nil {
			return "", ErrUnresolvableHost
		}
		if private {
			return "", ErrPrivateAddress
		}
	}
	return target.String(), nil
}

func (p URLPolicy) hostIsPrivate(ctx context.Context, host string) (bool, error) {
	lowerHost := strings.ToLower(strings.TrimSuffix(host, "."))
	if lowerHost == "localhost" || strings.HasSuffix(lowerHost, ".localhost") {
		return true, nil
	}

	ip := net.ParseIP(lowerHost)
	if ip != nil {
		return privateIP(ip), nil
	}

	lookup := p.LookupIP
	if lookup == nil {
		lookup = func(ctx context.Context, host string) ([]net.IP, error) {
			return net.DefaultResolver.LookupIP(ctx, "ip", host)
		}
	}
	lookupCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	addresses, err := lookup(lookupCtx, lowerHost)
	if err != nil || len(addresses) == 0 {
		return false, ErrUnresolvableHost
	}
	for _, address := range addresses {
		if privateIP(address) {
			return true, nil
		}
	}
	return false, nil
}

func privateIP(ip net.IP) bool {
	return ip.IsPrivate() ||
		ip.IsLoopback() ||
		ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast()
}
