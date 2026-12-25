package standard_test

import (
	"flag"
	"io/fs"
	"maps"
	"os"
	"path"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/tools/txtar"

	"github.com/fndtnlabs/ci/internal/standard"
)

const problemsSection = "problems"

var update = flag.Bool("update", false, "rewrite the goldens from the output")

func TestGoldens(t *testing.T) {
	t.Parallel()

	goldens := os.DirFS("testdata")

	names, err := fs.Glob(goldens, "*/*.txtar")
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range names {
		t.Run(strings.TrimSuffix(name, ".txtar"), func(t *testing.T) {
			t.Parallel()

			archive := readArchive(t, goldens, name)
			repository := repositoryOf(t, goldens, path.Dir(name))
			maps.Copy(repository, filesOf(archive))

			got := check(t, repository)
			last := &archive.Files[len(archive.Files)-1]

			if *update {
				last.Data = []byte(got)

				writeTestdata(t, name, txtar.Format(archive))

				return
			}

			if diff := cmp.Diff(string(last.Data), got); diff != "" {
				t.Errorf("problems (-want +got):\n%s", diff)
			}
		})
	}
}

func repositoryOf(t *testing.T, goldens fs.FS, group string) fstest.MapFS {
	t.Helper()

	repository := filesOf(readArchive(t, goldens, path.Join(group, "standard.txtar")))

	if group == "parser" {
		maps.Copy(repository, sharedByParsers(t))
	}

	return repository
}

func sharedByParsers(t *testing.T) fstest.MapFS {
	t.Helper()

	copies := os.DirFS("parser")

	names, err := fs.Glob(copies, "*.txt")
	if err != nil {
		t.Fatal(err)
	}

	shared := fstest.MapFS{}
	named := strings.NewReplacer("forma_test", "demo_test", `/forma"`, `/demo"`, "forma.", "demo.")

	for _, name := range names {
		text, err := fs.ReadFile(copies, name)
		if err != nil {
			t.Fatal(err)
		}

		shared[strings.TrimSuffix(name, ".txt")] = &fstest.MapFile{
			Data: []byte(named.Replace(string(text))),
		}
	}

	return shared
}

func check(t *testing.T, repository fstest.MapFS) string {
	t.Helper()

	maps.DeleteFunc(repository, func(_ string, file *fstest.MapFile) bool {
		return len(file.Data) == 0
	})

	problems, err := standard.Check(repository)
	if err != nil {
		t.Fatal(err)
	}

	var lines strings.Builder

	for _, problem := range problems {
		lines.WriteString(problem.String() + "\n")
	}

	return lines.String()
}

func filesOf(archive *txtar.Archive) fstest.MapFS {
	files := fstest.MapFS{}

	for _, file := range archive.Files {
		if file.Name != problemsSection {
			files[file.Name] = &fstest.MapFile{Data: file.Data}
		}
	}

	return files
}

func readArchive(t *testing.T, goldens fs.FS, name string) *txtar.Archive {
	t.Helper()

	text, err := fs.ReadFile(goldens, name)
	if err != nil {
		t.Fatal(err)
	}

	archive := txtar.Parse(text)

	if n := len(archive.Files); n == 0 || archive.Files[n-1].Name != problemsSection {
		t.Fatalf("%s does not end with the section %q", name, problemsSection)
	}

	return archive
}

func writeTestdata(t *testing.T, name string, text []byte) {
	t.Helper()

	root, err := os.OpenRoot("testdata")
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()

	if err := root.WriteFile(name, text, 0o600); err != nil {
		t.Fatal(err)
	}
}
