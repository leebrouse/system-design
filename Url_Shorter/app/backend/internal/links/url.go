package links

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

const maxURLLength = 4096

var (
	ErrInvalidURL        = errors.New("target must be a valid absolute URL")
	ErrUnsupportedScheme = errors.New("target must use http or https")
	ErrCredentialsInURL  = errors.New("target must not contain credentials")
	ErrSelfReference     = errors.New("target must not point to the short-link service")
	ErrPrivateAddress    = errors.New("target must not point to a private address")
	ErrURLTooLong        = errors.New("target URL is too long")
)

type URLPolicy struct {
	SelfHost     string
	AllowPrivate bool
}

func (p URLPolicy) Validate(rawURL string) (string, error) {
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
	if !p.AllowPrivate && isPrivateHost(target.Hostname()) {
		return "", ErrPrivateAddress
	}
	return target.String(), nil
}

func isPrivateHost(host string) bool {
	lowerHost := strings.ToLower(strings.TrimSuffix(host, "."))
	if lowerHost == "localhost" || strings.HasSuffix(lowerHost, ".localhost") {
		return true
	}

	ip := net.ParseIP(lowerHost)
	if ip == nil {
		return false
	}
	return ip.IsPrivate() ||
		ip.IsLoopback() ||
		ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast()
}
