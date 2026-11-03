package log

import (
	"fmt"
	"io"
	"os"
	"time"
)

var (
	stdout io.Writer = os.Stdout
	stderr io.Writer = os.Stderr
)

func Panic(err error, format string, args ...interface{}) {
	wrappedArgs := make([]any, 0, len(args)+1)
	wrappedArgs = append(wrappedArgs, args...)
	wrappedArgs = append(wrappedArgs, err)
	wrapped := fmt.Errorf(format+": %w", wrappedArgs...)
	Error("%v", wrapped)
	panic(wrapped)
}

func Info(format string, args ...interface{}) {
	logf(stdout, "INFO", format, args...)
}

func Error(format string, args ...interface{}) {
	logf(stderr, "ERROR", format, args...)
}

func logf(w io.Writer, level, format string, args ...interface{}) {
	_, _ = fmt.Fprintf(w, "%s %s ", time.Now().Format(time.RFC3339), level)
	_, _ = fmt.Fprintf(w, format, args...)
	_, _ = fmt.Fprintln(w)
}
