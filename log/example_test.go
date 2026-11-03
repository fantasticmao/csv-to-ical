package log

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestInfo(t *testing.T) {
	var buf bytes.Buffer
	stdout = &buf
	t.Cleanup(func() { stdout = os.Stdout })

	Info("hello %v", "world")

	line := strings.TrimSuffix(buf.String(), "\n")
	parts := strings.SplitN(line, " ", 3)
	assert.Len(t, parts, 3)
	_, err := time.Parse(time.RFC3339, parts[0])
	assert.Nil(t, err)
	assert.Equal(t, "INFO", parts[1])
	assert.Equal(t, "hello world", parts[2])
}

func TestPanic(t *testing.T) {
	var buf bytes.Buffer
	stderr = &buf
	t.Cleanup(func() { stderr = os.Stderr })

	root := errors.New("root")
	defer func() {
		recovered := recover()
		err, ok := recovered.(error)
		assert.True(t, ok)
		assert.ErrorIs(t, err, root)
		assert.Contains(t, buf.String(), "ERROR")
		assert.Contains(t, buf.String(), "boom")
		assert.Contains(t, buf.String(), "root")
	}()

	Panic(root, "boom")
}
