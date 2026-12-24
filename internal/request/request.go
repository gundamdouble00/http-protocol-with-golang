package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gundamdouble00/http-from-tcp/internal/headers"
)

var crlf = []byte("\r\n")

const BufferSize = 8
const (
	Initialized = iota
	Done
	ParsingHeaders
	ParsingBody
)

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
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
	req := &Request{
		State:   Initialized,
		Headers: make(headers.Headers),
		Body:    make([]byte, 0),
	}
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
		m, err1 := req.parse(buf[:readToIndex])
		if err1 != nil {
			return nil, err1
		}

		copy(buf, buf[m:readToIndex])
		readToIndex -= m
		if errors.Is(err, io.EOF) && req.State != Done {
			return nil, errors.New("error: incomplete request")
		}
	}
	return req, nil
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.State != Done {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}

		if n == 0 {
			break
		}
		totalBytesParsed += n
	}
	return totalBytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.State {
	case Initialized:
		reqLine, num, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if num == 0 {
			return 0, nil // need more data
		}
		r.State = ParsingHeaders
		r.RequestLine = *reqLine
		return num, nil

	case ParsingHeaders:
		n, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if done {
			r.State = ParsingBody
		}
		return n, nil

	case ParsingBody:
		value, hasKey := r.Headers.Get("Content-Length")
		if !hasKey {
			r.State = Done
			return 0, nil
		}

		length, err := strconv.Atoi(value)
		if err != nil {
			return 0, err
		}

		if len(r.Body) > length {
			return 0, errors.New("invalid content length")
		}

		r.Body = append(r.Body, data...)
		if len(r.Body) == length {
			r.State = Done
		}
		return len(data), nil

	case Done:
		return 0, errors.New("error: trying to read data in a done state")

	default:
		return 0, errors.New("error: unknown state")
	}
}

func parseRequestLine(reqByte []byte) (*RequestLine, int, error) {
	before, _, ok := bytes.Cut(reqByte, crlf)
	if !ok {
		return nil, 0, nil
	}

	reqLineParts := strings.Split(string(before), " ")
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
	if version != "HTTP/1.1" {
		return nil, 0, fmt.Errorf("invalid http version: %q", version)
	}

	return &RequestLine{
			HttpVersion:   "1.1",
			RequestTarget: target,
			Method:        method,
		},
		len(before) + len(crlf),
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
