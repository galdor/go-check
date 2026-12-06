package check

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
)

var PackagePrefix = reflect.TypeOf(Check{}).PkgPath() + "."

type formattedStacktraceEntry struct {
	location string
	name     string
}

func CurrentStacktrace() []runtime.Frame {
	pcs := make([]uintptr, 64)
	n := runtime.Callers(2, pcs) // skip runtime.Callers and CallStack
	frames := runtime.CallersFrames(pcs[:n])

	var stack []runtime.Frame

	for {
		frame, more := frames.Next()

		if frame.Function == "testing.tRunner" {
			break
		}

		if !strings.HasPrefix(frame.Function, PackagePrefix) {
			stack = append(stack, frame)
		}

		if !more {
			break
		}
	}

	return stack
}

func FormatStacktrace(stack []runtime.Frame) string {
	currentDirPath, _ := os.Getwd()

	var entries []formattedStacktraceEntry

	for _, frame := range stack {
		filePath := frame.File
		if currentDirPath != "" {
			relFilePath, err := filepath.Rel(currentDirPath, filePath)
			if err == nil && !strings.HasPrefix(relFilePath, "..") {
				filePath = relFilePath
			}
		}

		name := frame.Function

		// Strip the full package path and only keep the name
		if i := strings.LastIndexByte(name, '/'); i >= 0 {
			name = name[i+1:]
		}

		entries = append(entries, formattedStacktraceEntry{
			location: fmt.Sprintf("%s:%d", filePath, frame.Line),
			name:     name,
		})
	}

	locationWidth := 0
	for _, entry := range entries {
		locationWidth = max(locationWidth, len(entry.location))
	}

	var sb strings.Builder
	for i, entry := range entries {
		if i > 0 {
			sb.WriteByte('\n')
		}

		fmt.Fprintf(&sb, "%-*s %s",
			locationWidth, entry.location, entry.name)
	}

	return sb.String()
}
