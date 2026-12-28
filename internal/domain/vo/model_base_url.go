package vo

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrModelBaseURLEmpty   = errors.New("model base URL must not be empty")
	ErrModelBaseURLTooLong = errors.New("model base URL must not exceed 2048 characters")
	ErrModelBaseURLInvalid = errors.New("invalid model base URL")
)

type ModelBaseURL struct {
	value string
}

func NewModelBaseURL(value string) (ModelBaseURL, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return ModelBaseURL{}, ErrModelBaseURLEmpty
	}

	if !utf8.ValidString(value) {
		return ModelBaseURL{}, ErrModelBaseURLInvalid
	}

	if utf8.RuneCountInString(value) > 2048 {
		return ModelBaseURL{}, ErrModelBaseURLTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ModelBaseURL{}, ErrModelBaseURLInvalid
		}
	}

	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return ModelBaseURL{}, ErrModelBaseURLInvalid
	}

	return ModelBaseURL{value: value}, nil
}

func (u ModelBaseURL) String() string {
	return u.value
}

func (u ModelBaseURL) Equal(other ModelBaseURL) bool {
	return u.value == other.value
}
