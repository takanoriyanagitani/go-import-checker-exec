package cexec

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"iter"
	"os/exec"

	ce "github.com/takanoriyanagitani/go-import-checker-exec"
)

var (
	ErrEmptyCommand error = errors.New("command unset")
)

type Config struct {
	CommandName string
	Arguments   []string
}

func (c Config) ToCommand(ctx context.Context) *exec.Cmd {
	//nolint:gosec // The use of the user specified cmd is expected
	return exec.CommandContext(
		ctx,
		c.CommandName,
		c.Arguments...,
	)
}

//nolint:gocognit,cyclop,funlen
func (c Config) ToReporter() ce.FileReporter {
	return func(
		ctx context.Context,
		files []ce.FileDto,
	) iter.Seq2[ce.ReportDto, error] {
		return func(yield func(ce.ReportDto, error) bool) {
			var cmd *exec.Cmd = c.ToCommand(ctx)

			if "" == c.CommandName {
				yield(ce.ReportDto{}, ErrEmptyCommand)
				return
			}

			input, err := cmd.StdinPipe()
			if nil != err {
				yield(ce.ReportDto{}, err)
				return
			}

			output, err := cmd.StdoutPipe()
			if nil != err {
				yield(ce.ReportDto{}, err)
				return
			}
			defer output.Close() //nolint:errcheck

			err = cmd.Start()
			if nil != err {
				yield(ce.ReportDto{}, err)
				return
			}

			ierr := make(chan error)
			go func() {
				defer input.Close() //nolint:errcheck
				defer close(ierr)

				var enc *json.Encoder = json.NewEncoder(input)

				for _, file := range files {
					eerr := enc.Encode(file)
					if nil != eerr {
						ierr <- eerr
					}
				}
			}()

			var dec *json.Decoder = json.NewDecoder(output)
			var report ce.ReportDto
			for {
				derr := dec.Decode(&report)
				if io.EOF == derr {
					break
				}
				if !yield(report, derr) {
					return
				}
			}

			err = cmd.Wait()
			if nil != err {
				yield(ce.ReportDto{}, err)
			}
		}
	}
}
