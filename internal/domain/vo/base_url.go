package vo

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrBaseURLEmpty   = errors.New("base URL must not be empty")
	ErrBaseURLTooLong = errors.New("base URL must not exceed 2048 characters")
	ErrBaseURLInvalid = errors.New("invalid base URL")
)

type BaseURL struct {
	value string
}

func NewBaseURL(value string) (BaseURL, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return BaseURL{}, ErrBaseURLEmpty
	}

	if !utf8.ValidString(value) {
		return BaseURL{}, ErrBaseURLInvalid
	}

	if utf8.RuneCountInString(value) > 2048 {
		return BaseURL{}, ErrBaseURLTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return BaseURL{}, ErrBaseURLInvalid
		}
	}

	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return BaseURL{}, ErrBaseURLInvalid
	}

	return BaseURL{value: value}, nil
}

func (u BaseURL) String() string {
	return u.value
}

func (u BaseURL) Equal(other BaseURL) bool {
	return u.value == other.value
}
