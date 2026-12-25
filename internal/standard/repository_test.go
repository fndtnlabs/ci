package standard_test

import (
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/fndtnlabs/ci/internal/standard"
)

func TestCheckFailsOnARepositoryItCannotRead(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		file string
		text string
		want string
	}{
		{"no module path", "go.mod", "go 1.26.0\n", "go.mod names no module"},
		{"broken go.mod", "go.mod", "module\n", "go.mod:1: usage: module"},
		{"broken code", "demo.go", "package\n", "demo.go:1:9: expected"},
		{"broken lint settings", ".golangci.local.yml", "linters: [\n", "parse .golangci.local.yml: "},
		{
			"broken fuzz input",
			".github/workflows/ci.yml",
			"jobs: {go: {uses: ./.github/workflows/go.yml, with: {fuzz: '[{]'}}}\n",
			"parse the fuzz input of .github/workflows/ci.yml: ",
		},
		{"broken tasks", "Taskfile.yml", "tasks: [\n", "parse Taskfile.yml: "},
		{"broken workflow", ".github/workflows/ci.yml", "jobs: [\n", "parse .github/workflows/ci.yml: "},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			goldens := os.DirFS("testdata")
			repository := repositoryOf(t, goldens, "library")
			maps.Copy(repository, filesOf(readArchive(t, goldens, "library/layer-rules.txtar")))
			repository[test.file].Data = []byte(test.text)

			problems, err := standard.Check(repository)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("problems %v, error %v, want an error with %q", problems, err, test.want)
			}
		})
	}
}
