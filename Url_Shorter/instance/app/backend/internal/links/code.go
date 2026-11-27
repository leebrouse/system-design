package links

import (
	"crypto/rand"
	"errors"
	"math/big"
	"regexp"
	"strings"
)

const (
	codeLength = 8
	base62     = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

var (
	ErrInvalidAlias  = errors.New("alias must be 4-16 URL-safe characters")
	ErrReservedAlias = errors.New("alias is reserved")

	aliasPattern = regexp.MustCompile(`^[0-9A-Za-z_-]{4,16}$`)
	reserved     = map[string]struct{}{
		"admin":     {},
		"api":       {},
		"app":       {},
		"assets":    {},
		"dashboard": {},
		"healthz":   {},
		"links":     {},
		"login":     {},
		"me":        {},
		"metrics":   {},
		"readyz":    {},
		"register":  {},
		"settings":  {},
		"static":    {},
	}
)

func GenerateCode() (string, error) {
	result := make([]byte, codeLength)
	limit := big.NewInt(int64(len(base62)))
	for i := range result {
		index, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", err
		}
		result[i] = base62[index.Int64()]
	}
	return string(result), nil
}

func ValidateAlias(alias string) error {
	if _, exists := reserved[strings.ToLower(alias)]; exists {
		return ErrReservedAlias
	}
	if !aliasPattern.MatchString(alias) {
		return ErrInvalidAlias
	}
	return nil
}
