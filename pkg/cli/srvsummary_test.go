package cli

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/enuesaa/difii/pkg/repository"
	"github.com/stretchr/testify/assert"
)

func TestSummaryDiffsCount(t *testing.T) {
	cases := []struct {
		workDir    string
		compareDir string
		diff       string
	}{
		{
			workDir:    "../../testdata/simple-a",
			compareDir: "../../testdata/simple-b",
			diff:       "-0 +1",
		},
		{
			workDir:    "../../testdata/random-a",
			compareDir: "../../testdata/random-b",
			diff:       "-5 +4",
		},
		{
			workDir:    "../../testdata/tourism-a",
			compareDir: "../../testdata/tourism-b",
			diff:       "-2 +2",
		},
	}

	for _, tc := range cases {
		input := CliInput{
			CompareDir:  tc.compareDir,
			WorkDir:     tc.workDir,
			Includes:    make([]string, 0),
			Interactive: true,
			Task:        TaskSummary,
		}

		repos := repository.NewMock()
		summarySrv := NewSummaryService(repos)
		summarySrv.Render(input)
		assert.Equal(t, fmt.Sprintf("%s diffs in main.md \n", tc.diff), repos.Log.(*repository.LogMock).Out)
	}
}

func TestSummaryOnlyNestedFile(t *testing.T) {
	workDir, err := filepath.Abs("../../testdata/tourism-a")
	assert.NoError(t, err)
	compareDir, err := filepath.Abs("../../testdata/tourism-nested-files")
	assert.NoError(t, err)

	sep := string(filepath.Separator)
	nested := filepath.Join("nested", "main.md")
	for _, only := range []string{nested, "." + sep + nested} {
		repos := repository.NewMock()
		cmd := New(repos)
		cmd.SetArgs([]string{workDir, compareDir + sep, "--only", only})
		assert.NoError(t, cmd.Execute())
		assert.Equal(t, "-0 +2 diffs in nested/main.md \n", repos.Log.(*repository.LogMock).Out, only)
	}
}

func TestSummaryForMultiFiles(t *testing.T) {
	cases := []struct {
		workDir    string
		compareDir string
		diff       string
	}{
		{
			workDir:    "../../testdata/tourism-a/",
			compareDir: "../../testdata/tourism-nested-files/",
			diff:       "-0 +0 diffs in main.md \n-0 +2 diffs in nested/main.md ",
		},
		{
			workDir:    "../../testdata/tourism-a",
			compareDir: "../../testdata/tourism-filename-changed",
			diff: `-0 +8 diffs in changed.md 
-8 +0 diffs in main.md `,
		},
		{
			workDir:    "../../testdata/tourism-a",
			compareDir: "../../testdata/tourism-sub-files",
			diff: `-0 +0 diffs in main.md 
-0 +2 diffs in sub.md 
-0 +2 diffs in subsub.md `,
		},
	}

	for _, tc := range cases {
		input := CliInput{
			CompareDir:  tc.compareDir,
			WorkDir:     tc.workDir,
			Includes:    make([]string, 0),
			Interactive: true,
			Task:        TaskSummary,
		}

		repos := repository.NewMock()
		summarySrv := NewSummaryService(repos)
		summarySrv.Render(input)
		assert.Equal(t, fmt.Sprintf("%s\n", tc.diff), repos.Log.(*repository.LogMock).Out)
	}
}
