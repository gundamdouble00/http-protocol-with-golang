package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseHeaders(t *testing.T) {
	t.Run("Valid single header", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host: localhost:42069\r\n\r\n")
		n, done, err := headers.Parse(data)
		_, ok := headers["Host"]
		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.Equal(t, 23, n)
		assert.False(t, done)
		assert.False(t, ok)
	})
	t.Run("Invalid spacing header", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("\t\tHost: localhost:42069\r\n\r\n")
		n, done, err := headers.Parse(data)
		require.Error(t, err)
		assert.Equal(t, 0, n)
		assert.False(t, done)
	})
	t.Run("Invalid header key", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("\t\tH©st: localhost:42069\r\n\r\n")
		n, done, err := headers.Parse(data)
		require.Error(t, err)
		assert.Equal(t, 0, n)
		assert.False(t, done)
	})
	t.Run("Valid single header with extra whitespace", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host:\tlocalhost:42069\t\r\n\r\n")
		n, done, err := headers.Parse(data)
		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.Equal(t, len(data)-len(crlf), n)
		assert.False(t, done)
	})
	t.Run("Valid done", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("\r\n")
		n, done, err := headers.Parse(data)
		require.NoError(t, err)
		assert.Equal(t, len(crlf), n)
		assert.True(t, done)
	})
	t.Run("Valid 2 headers with existing headers", func(t *testing.T) {
		headers := NewHeaders()
		headers["Existing"] = "headers"
		data := []byte("Host: localhost:42069\r\nContent-Type: application/json\r\n\r\n")

		_, ok := headers["Host"]
		assert.False(t, ok)

		// "Host" header
		n1, done, err := headers.Parse(data)
		require.NoError(t, err)
		assert.Equal(t, "headers", headers["Existing"])
		assert.Equal(t, len("Host: localhost:42069\r\n"), n1)
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.False(t, done)
		assert.Nil(t, err)

		// "Content-Type" header
		n2, done, err := headers.Parse(data[n1:])
		require.NoError(t, err)
		assert.Equal(t, "headers", headers["Existing"])
		assert.Equal(t, len("ConTent-TypE: application/json\r\n"), n2)
		assert.Equal(t, "application/json", headers["content-type"])
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.False(t, done)

		// End of headers
		n3, done, err := headers.Parse(data[(n1 + n2):])
		require.NoError(t, err)
		assert.Equal(t, len(crlf), n3)
		assert.True(t, done)
	})
	t.Run("Valid header with multiple values", func(t *testing.T) {
		headers := NewHeaders()
		headers["host"] = "localhost:42069"
		headers["content-type"] = "text/html"
		data := []byte("Content-Type: charset=UTF-8\r\n\r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.Equal(t, "text/html, charset=UTF-8", headers["content-type"])
		assert.Equal(t, len(data)-len(crlf), n)
		assert.False(t, done)
	})
}
