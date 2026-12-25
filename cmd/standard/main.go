// Standard reports where the repository in the working directory departs from the standard of
// fndtn's Go repositories, one problem per line. It exits with status 1 when it reports one and 2
// when it cannot read the repository.
package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/fndtnlabs/ci/internal/standard"
)

const (
	exitDeparted = 1
	exitFailed   = 2
)

func main() {
	os.Exit(run(os.DirFS("."), os.Stdout, os.Stderr))
}

func run(repository fs.FS, stdout, stderr io.Writer) int {
	problems, err := standard.Check(repository)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "standard:", err)

		return exitFailed
	}

	for _, problem := range problems {
		_, _ = fmt.Fprintln(stdout, problem)
	}

	if len(problems) > 0 {
		return exitDeparted
	}

	return 0
}
