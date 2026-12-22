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

	if strings.ContainsAny(string(key), " \t\r\n") {
		return 0, false, fmt.Errorf("error: invalid header key (has spaces)")
	}

	h[string(key)] = strings.TrimSpace(string(value))
	return byCons, false, nil
}
