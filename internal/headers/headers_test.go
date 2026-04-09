package headers

import (
	"log"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeader(t *testing.T) {
	// Test valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	_, ok := headers["Host"]
	assert.False(t, ok)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: capital letters
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	val, _ := headers["host"]

	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", val)
	assert.Equal(t, 23, n)
	assert.False(t, done)

	// Test: invalid characters
	headers = NewHeaders()
	data = []byte("H©st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Multiple header values
	headers = NewHeaders()
	data = []byte("Accept: text/html\r\nAccept: application/json\r\n\r\n")
	n, done, err = headers.Parse(data)
	val, _ = headers["accept"]
	require.NoError(t, err)
	assert.Equal(t, "text/html", val)
	assert.False(t, done)
	data = data[n:]
	n, done, err = headers.Parse(data)
	val, _ = headers["accept"]
	log.Printf("The value: %s", val)
	require.NoError(t, err)
	assert.Equal(t, "text/html, application/json", val)
	assert.False(t, done)
}
