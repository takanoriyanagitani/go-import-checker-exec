package main

import (
	"context"
	"iter"
	"os"

	ce "github.com/takanoriyanagitani/go-import-checker-exec"
	ex "github.com/takanoriyanagitani/go-import-checker-exec/checker/exec"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/singlechecker"
)

//nolint:gochecknoglobals
var path2cmd string = os.Getenv("ENV_PASS_TO_CHECKER")

//nolint:gochecknoglobals
var cfg ex.Config = ex.Config{
	CommandName: path2cmd,
	Arguments:   []string{},
}

//nolint:gochecknoglobals
var reporter ce.FileReporter = cfg.ToReporter()

//nolint:gochecknoglobals
var raw ce.RawReporter = reporter.ToRaw().ToRawReporter()

//nolint:gochecknoglobals
var ana *analysis.Analyzer = &analysis.Analyzer{
	Name: "import_checker_external",
	Doc:  "Imports checker using the external program " + path2cmd,
	Run: func(pass *analysis.Pass) (any, error) {
		var reports iter.Seq2[analysis.Diagnostic, error] = raw(
			context.Background(),
			pass,
		)
		for rep, err := range reports {
			if nil != err {
				return nil, err
			}

			pass.Report(rep)
		}
		return nil, nil //nolint:nilnil
	},
}

func main() {
	singlechecker.Main(ana)
}
