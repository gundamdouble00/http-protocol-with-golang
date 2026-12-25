package response

import (
	"fmt"
	"io"

	"github.com/gundamdouble00/http-from-tcp/internal/headers"
)

type StatusCode int

var crlf = "\r\n"

const (
	OK                  StatusCode = 200
	BadRequest          StatusCode = 400
	InternalServerError StatusCode = 500
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	phrase := "HTTP/1.1 " + fmt.Sprintf("%d", statusCode)
	switch statusCode {
	case 200:
		phrase += " OK"
	case 400:
		phrase += " Bad Request"
	case 500:
		phrase += " Internal Server Error"
	default:
		phrase += " "
	}
	phrase += crlf
	_, err := w.Write([]byte(phrase))
	return err
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h["content-length"] = fmt.Sprintf("%d", contentLen)
	h["connection"] = "close"
	h["content-type"] = "text/plain"
	return h
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	for key, value := range headers {
		_, err := fmt.Fprintf(w, "%s: %s\r\n", key, value)
		if err != nil {
			return err
		}
	}
	_, err := w.Write([]byte(crlf))
	return err
}
