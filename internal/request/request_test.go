package request

import (
	"io"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type chunkReader struct {
	data            string
	numBytesPerRead int
	pos             int
}

// Read reads up to len(p) or numBytesPerRead bytes from the string per call
// its useful for simulating reading a variable number of bytes per chunk from a network connection
func (cr *chunkReader) Read(p []byte) (n int, err error) {
	if cr.pos >= len(cr.data) {
		return 0, io.EOF
	}
	endIndex := cr.pos + cr.numBytesPerRead
	endIndex = min(endIndex, len(cr.data))
	n = copy(p, cr.data[cr.pos:endIndex])
	cr.pos += n

	return n, nil
}

func TestRequestLineParse(t *testing.T) {
	t.Run("Good GET Request line", func(t *testing.T) {
		reader := &chunkReader{
			data:            "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
			numBytesPerRead: 1,
		}
		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "GET", r.RequestLine.Method)
		assert.Equal(t, "/", r.RequestLine.RequestTarget)
		assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	})

	t.Run("Good GET Request line with path", func(t *testing.T) {
		reader := &chunkReader{
			data: "GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		}
		reader.numBytesPerRead = len(reader.data)
		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "GET", r.RequestLine.Method)
		assert.Equal(t, "/coffee", r.RequestLine.RequestTarget)
		assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	})

	t.Run("Good GET Request line with path", func(t *testing.T) {
		reader := &chunkReader{
			data: "GET /users/22521214 HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		}
		reader.numBytesPerRead = rand.IntN(len(reader.data)-1) + 1
		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "GET", r.RequestLine.Method)
		assert.Equal(t, "/users/22521214", r.RequestLine.RequestTarget)
		assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	})

	t.Run("Good POST Request line with path", func(t *testing.T) {
		reader := &chunkReader{
			data: "POST /checkout HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		}
		reader.numBytesPerRead = rand.IntN(len(reader.data)-1) + 1
		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "POST", r.RequestLine.Method)
		assert.Equal(t, "/checkout", r.RequestLine.RequestTarget)
		assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	})

	t.Run("Invalid number of parts in request line", func(t *testing.T) {
		reader := &chunkReader{
			data: "/coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		}
		reader.numBytesPerRead = rand.IntN(len(reader.data)-1) + 1
		r, err := RequestFromReader(reader)
		require.Error(t, err)
		require.Nil(t, r)

		reader = &chunkReader{
			data: "GET HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		}
		reader.numBytesPerRead = rand.IntN(len(reader.data)-1) + 1
		r, err = RequestFromReader(reader)
		require.Error(t, err)
		require.Nil(t, r)
	})

	t.Run("Invalid method (out of order) Request line", func(t *testing.T) {
		reader := &chunkReader{
			data: "GET HTTP/1.1 /coffee\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		}
		reader.numBytesPerRead = rand.IntN(len(reader.data)-1) + 1
		r, err := RequestFromReader(reader)
		require.Error(t, err)
		require.Nil(t, r)

		reader = &chunkReader{
			data: "/coffee GET HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		}
		reader.numBytesPerRead = rand.IntN(len(reader.data)-1) + 1
		r, err = RequestFromReader(reader)
		require.Error(t, err)
		require.Nil(t, r)
	})

	t.Run("Invalid version in Request line", func(t *testing.T) {
		reader := &chunkReader{
			data: "GET /coffee HTTP/2.0\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		}
		reader.numBytesPerRead = rand.IntN(len(reader.data)-1) + 1
		r, err := RequestFromReader(reader)
		require.Error(t, err)
		require.Nil(t, r)
	})

	t.Run("Missing request line", func(t *testing.T) {
		reader := &chunkReader{
			data: "\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		}
		reader.numBytesPerRead = rand.IntN(len(reader.data)-1) + 1
		r, err := RequestFromReader(reader)
		require.Error(t, err)
		require.Nil(t, r)
	})

	t.Run("Lowercase method", func(t *testing.T) {
		reader := &chunkReader{
			data: "get / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		}
		reader.numBytesPerRead = rand.IntN(len(reader.data)-1) + 1
		r, err := RequestFromReader(reader)
		require.Error(t, err)
		require.Nil(t, r)
	})

	t.Run("Empty target", func(t *testing.T) {
		reader := &chunkReader{
			data: "GET  HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		}
		reader.numBytesPerRead = rand.IntN(len(reader.data)-1) + 1
		r, err := RequestFromReader(reader)
		require.Error(t, err)
		require.Nil(t, r)
	})
}

func TestHeadersParse(t *testing.T) {
	t.Run("Standard Headers", func(t *testing.T) {
		// 1st case
		reader := &chunkReader{
			data:            "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
			numBytesPerRead: 3,
		}
		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "localhost:42069", r.Headers["host"])
		assert.Equal(t, "curl/7.81.0", r.Headers["user-agent"])
		assert.Equal(t, "*/*", r.Headers["accept"])

		// 2nd case
		reader = &chunkReader{
			data:            "GET /users/22521214 HTTP/1.1\r\nHost: boot.dev\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
			numBytesPerRead: 1,
		}
		r, err = RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "boot.dev", r.Headers["host"])
		assert.Equal(t, "curl/7.81.0", r.Headers["user-agent"])
		assert.Equal(t, "*/*", r.Headers["accept"])
	})
	t.Run("Empty Headers", func(t *testing.T) {
		reader := &chunkReader{
			data:            "GET / HTTP/1.1\r\n\r\n",
			numBytesPerRead: 3,
		}
		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		_, ok1 := r.Headers["host"]
		_, ok2 := r.Headers["user-agent"]
		_, ok3 := r.Headers["accept"]
		require.False(t, ok1)
		require.False(t, ok2)
		require.False(t, ok3)
	})
	t.Run("Malformed Header", func(t *testing.T) {
		// 1st case
		reader := &chunkReader{
			data:            "GET / HTTP/1.1\r\nHost localhost:42069\r\n\r\n",
			numBytesPerRead: 3,
		}
		r, err := RequestFromReader(reader)
		require.Error(t, err)
		require.Nil(t, r)

		// 2nd case
		reader = &chunkReader{
			data:            "GET / HTTP/1.1\r\nHost :localhost:42069\r\n\r\n",
			numBytesPerRead: 3,
		}
		r, err = RequestFromReader(reader)
		require.Error(t, err)
		require.Nil(t, r)
	})
	t.Run("Duplicate Headers", func(t *testing.T) {
		reader := &chunkReader{
			data:            "GET /posts/10977222 HTTP/1.1\r\nHost: boot.dev\r\nContent-Type: application/json\r\nContent-Type: text/html\r\n\r\n",
			numBytesPerRead: 12,
		}
		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "boot.dev", r.Headers["host"])
		assert.Equal(t, "application/json, text/html", r.Headers["content-type"])
	})
	t.Run("Case Insensitive Headers", func(t *testing.T) {
		reader := &chunkReader{
			data:            "GET /posts/10977222 HTTP/1.1\r\nHost: boot.dev\r\nCONTENT-TYPE: application/json\r\nCoNtEnT-TyPe: text/html\r\n\r\n",
			numBytesPerRead: 8,
		}
		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "boot.dev", r.Headers["host"])
		assert.Equal(t, "application/json, text/html", r.Headers["content-type"])
	})
	t.Run("Missing End of Headers", func(t *testing.T) {
		reader := &chunkReader{
			data:            "GET /posts/10977222 HTTP/1.1\r\nHost: boot.dev\r\n",
			numBytesPerRead: 8,
		}
		r, err := RequestFromReader(reader)
		require.Error(t, err)
		require.Nil(t, r)
	})
}

func TestParseBody(t *testing.T) {
	t.Run("Standard Body", func(t *testing.T) {
		reader := &chunkReader{
			data: "POST /submit HTTP/1.1\r\n" +
				"Host: localhost:42069\r\n" +
				"Content-Length: 13\r\n" +
				"\r\n" +
				"hello world!\n",
			numBytesPerRead: 3,
		}
		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "hello world!\n", string(r.Body))
	})
	t.Run("Empty Body, 0 reported content length", func(t *testing.T) {
		reader := &chunkReader{
			data: "POST /submit HTTP/1.1\r\n" +
				"Host: localhost:42069\r\n" +
				"Content-Length: 0\r\n" +
				"\r\n",
			numBytesPerRead: 1,
		}
		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "", string(r.Body))
	})
	t.Run("Empty Body, no reported content length", func(t *testing.T) {
		reader := &chunkReader{
			data: "POST /submit HTTP/1.1\r\n" +
				"Host: localhost:42069\r\n" +
				"\r\n",
			numBytesPerRead: 18,
		}
		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "", string(r.Body))
	})
	t.Run("Body shorter than reported content length", func(t *testing.T) {
		reader := &chunkReader{
			data: "POST /submit HTTP/1.1\r\n" +
				"Host: localhost:42069\r\n" +
				"Content-Length: 20\r\n" +
				"\r\n" +
				"partial content",
			numBytesPerRead: 3,
		}
		r, err := RequestFromReader(reader)
		require.Error(t, err)
		require.Nil(t, r)
	})
	t.Run("No Content-Length but Body Exists", func(t *testing.T) {
		reader := &chunkReader{
			data: "POST /submit HTTP/1.1\r\n" +
				"Host: localhost:42069\r\n" +
				"\r\n" +
				"partial content",
			numBytesPerRead: 3,
		}
		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "", string(r.Body))
	})
}
