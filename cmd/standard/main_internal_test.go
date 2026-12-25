package main

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestRunExitsWithWhatItFound(t *testing.T) {
	t.Parallel()

	module := &fstest.MapFile{Data: []byte("module github.com/fndtnlabs/demo\n\ngo 1.26.0\n")}

	for _, test := range []struct {
		name       string
		repository fstest.MapFS
		code       int
		stdout     string
		stderr     string
	}{
		{
			name:       "departures",
			repository: fstest.MapFS{"go.mod": module},
			code:       exitDeparted,
			stdout:     "LICENSE: Add this file: every repository has it.\n",
		},
		{
			name:   "no repository",
			code:   exitFailed,
			stderr: "standard: open go.mod: file does not exist\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr strings.Builder

			code := run(test.repository, &stdout, &stderr)
			if code != test.code || !strings.Contains(stdout.String(), test.stdout) ||
				stderr.String() != test.stderr {
				t.Errorf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
		})
	}
}
