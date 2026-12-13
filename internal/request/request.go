package request

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	req, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("couldn't read request: %w", err)
	}

	reqStr := string(req)
	parsedReq, err := parseRequestLine(reqStr)
	if err != nil {
		return nil, err
	}

	return parsedReq, nil
}

func parseRequestLine(reqStr string) (*Request, error) {
	reqLine, _, found := strings.Cut(reqStr, "\r\n")
	if !found {
		return nil, errors.New("invalid request message")
	}

	reqLineParts := strings.Split(reqLine, " ")
	if len(reqLineParts) != 3 {
		return nil, fmt.Errorf("invalid request line (expected 3 parts got %d)", len(reqLineParts))
	}

	/*
		Valid request line: GET /coffee HTTP/1.1
	*/

	// Check request's method
	method := reqLineParts[0]
	if !checkHttpMethod(method) {
		return nil, errors.New("invalid method format")
	}

	// Check request's target
	target := reqLineParts[1]
	if len(target) == 0 {
		return nil, errors.New("invalid request target")
	}

	//Check http version
	version := reqLineParts[2]
	versionParts := strings.Split(version, "/")
	if len(versionParts) != 2 {
		return nil, errors.New("invalid http version")
	}

	if versionParts[0] != "HTTP" || versionParts[1] != "1.1" {
		return nil, errors.New("invalid http version")
	}

	return &Request{
		RequestLine: RequestLine{
			HttpVersion:   "1.1",
			RequestTarget: target,
			Method:        method,
		},
	}, nil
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
