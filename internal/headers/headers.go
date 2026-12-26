package headers

import (
	"bytes"
	"fmt"
	"strings"
)

type Headers map[string]string

var crlf = []byte("\r\n")

func NewHeaders() Headers {
	return make(Headers)
}

func (h Headers) Get(key string) (string, bool) {
	key = strings.ToLower(key)
	value, ok := h[key]
	if !ok {
		return "", false
	}

	return value, true
}

func (h Headers) Set(key, value string) {
	h[strings.ToLower(key)] = value
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	before, _, ok := bytes.Cut(data, crlf)
	if !ok {
		return 0, false, nil
	}

	if len(before) == 0 {
		return len(crlf), true, nil
	}

	byCons := len(before) + len(crlf)
	key, value, ok := bytes.Cut(before, []byte(":"))
	if !ok {
		return 0, false, fmt.Errorf("error: invalid header parts")
	}

	keyStr := string(key)
	if len(keyStr) == 0 {
		return 0, false, fmt.Errorf("error: invalid header key (missing)")
	}

	keyStr = strings.ToLower(keyStr)
	for _, ch := range keyStr {
		if !checkValidChar(ch) {
			return 0, false, fmt.Errorf("error: invalid header key (has invalid letters)")
		}
	}

	currentVal, ok := h[keyStr]
	valueStr := strings.TrimSpace(string(value))
	if !ok {
		h[keyStr] = valueStr
	} else {
		h[keyStr] = currentVal + ", " + valueStr
	}
	return byCons, false, nil
}

func checkValidChar(ch rune) bool {
	if ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') || ('0' <= ch && ch <= '9') {
		return true
	}

	switch ch {
	case
		rune('!'),
		rune('#'),
		rune('$'),
		rune('%'),
		rune('&'),
		rune('\''),
		rune('*'),
		rune('+'),
		rune('-'),
		rune('.'),
		rune('^'),
		rune('_'),
		rune('`'),
		rune('|'),
		rune('~'):
		return true
	default:
		return false
	}
}
