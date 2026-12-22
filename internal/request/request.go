package request

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const BufferSize = 8

const (
	Initialized = iota
	Done
)

type Request struct {
	RequestLine RequestLine
	State       int
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	readToIndex := 0
	buf := make([]byte, BufferSize)
	req := Request{State: Initialized}
	for req.State != Done {
		if readToIndex >= len(buf) {
			newBuf := make([]byte, len(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}
		n, err := reader.Read(buf[readToIndex:])
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}

		readToIndex += n
		m, err := req.parse(buf[:readToIndex])
		if err != nil {
			return nil, err
		}

		copy(buf, buf[m:readToIndex])
		readToIndex -= m

		if errors.Is(err, io.EOF) && req.State != Done {
			return nil, errors.New("error: incomplete request")
		}
	}
	return &req, nil
}

func (r *Request) parse(data []byte) (int, error) {
	switch r.State {
	case Initialized:
		reqLine, num, err := parseRequestLine(string(data))
		if err != nil {
			return 0, err
		}
		if num == 0 {
			return 0, nil // need more data
		}
		r.State = Done
		r.RequestLine = *reqLine
		return num, nil

	case Done:
		return 0, errors.New("error: trying to read data in a done state")

	default:
		return 0, errors.New("error: unknown state")
	}
}

func parseRequestLine(reqStr string) (*RequestLine, int, error) {
	reqLine, _, found := strings.Cut(reqStr, "\r\n")
	if !found {
		return nil, 0, nil
	}

	reqLineParts := strings.Split(reqLine, " ")
	if len(reqLineParts) != 3 {
		return nil, 0, fmt.Errorf("invalid request line (expected: 3 parts, got: %d)", len(reqLineParts))
	}

	// Valid request line: GET /coffee HTTP/1.1

	// Check request's method
	method := reqLineParts[0]
	if !checkHttpMethod(method) {
		return nil, 0, errors.New("invalid method format")
	}

	// Check request's target
	target := reqLineParts[1]
	if len(target) == 0 {
		return nil, 0, errors.New("invalid request target")
	}

	//Check http version
	version := reqLineParts[2]
	versionParts := strings.Split(version, "/")
	if len(versionParts) != 2 {
		return nil, 0, errors.New("invalid http version")
	}

	if versionParts[0] != "HTTP" || versionParts[1] != "1.1" {
		return nil, 0, errors.New("invalid http version")
	}

	return &RequestLine{
			HttpVersion:   "1.1",
			RequestTarget: target,
			Method:        method,
		},
		len(reqLine),
		nil
}

func checkHttpMethod(method string) bool {
	switch method {
	case
		http.MethodGet,
		http.MethodPost,
		http.MethodHead,
		http.MethodPut,
		http.MethodPatch,
		http.MethodDelete,
		http.MethodConnect,
		http.MethodOptions,
		http.MethodTrace:
		return true
	default:
		return false
	}
}
