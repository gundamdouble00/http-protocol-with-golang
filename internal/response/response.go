package response

import (
	"fmt"
	"io"

	"github.com/gundamdouble00/http-from-tcp/internal/headers"
)

var crlf = "\r\n"

type StatusCode int
type WriterState int

type Writer struct {
	IOWriter    io.Writer
	writerState WriterState
}

const (
	OK                  StatusCode = 200
	BadRequest          StatusCode = 400
	InternalServerError StatusCode = 500
)

const (
	stateStatusLine WriterState = iota
	stateHeaders
	stateBody
	stateDone
)

func NewWriter() *Writer {
	writer := &Writer{
		writerState: stateStatusLine,
	}
	return writer
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.writerState != stateStatusLine {
		return fmt.Errorf("error: wrong state (expected: %v, got: %v) - WriteStatusLine", stateStatusLine, w.writerState)
	}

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
	_, err := w.IOWriter.Write([]byte(phrase))
	if err == nil {
		w.writerState = stateHeaders
	}
	return err
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.writerState != stateHeaders {
		return fmt.Errorf("error: wrong state (expected: %v, got: %v) - WriteHeaders", stateHeaders, w.writerState)
	}

	for key, value := range headers {
		_, err := fmt.Fprintf(w.IOWriter, "%s: %s\r\n", key, value)
		if err != nil {
			return err
		}
	}
	_, err := w.IOWriter.Write([]byte(crlf))
	if err == nil {
		w.writerState = stateBody
	}
	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.writerState != stateBody {
		return 0, fmt.Errorf("error: wrong state (expected: %v, got: %v) - WriteBody", stateBody, w.writerState)
	}

	w.writerState = stateDone
	return w.IOWriter.Write(p)
}
