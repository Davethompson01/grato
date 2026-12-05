package worker

import (
	"context"
	"fmt"

	"github.com/Davethompson01/grato.git/internals/analyzer"
	"github.com/Davethompson01/grato.git/internals/output"
	"github.com/Davethompson01/grato.git/internals/scanner"
	"github.com/Davethompson01/grato.git/parser"
)

type Job struct {
	RepositoryPath string
	Response       chan JobResult
}

type JobResult struct {
	Result *Result
	Err    error
}

type Result struct {
	Repository *scanner.Result  `json:"repository"`
	Parsing    *parser.Result   `json:"parsing"`
	Analysis   *analyzer.Result `json:"analysis"`
}

type Worker struct {
	jobs       chan Job
	outputPath string
}

func New(outputPath string) *Worker {
	return &Worker{
		jobs:       make(chan Job),
		outputPath: outputPath,
	}
}

func (w *Worker) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return

			case job, ok := <-w.jobs:
				if !ok {
					return
				}

				result, err := w.process(ctx, job.RepositoryPath)

				select {
				case job.Response <- JobResult{
					Result: result,
					Err:    err,
				}:

				case <-ctx.Done():
					return
				}
			}
		}
	}()
}

func (w *Worker) Submit(
	ctx context.Context,
	repositoryPath string,
) (*Result, error) {
	response := make(chan JobResult, 1)

	job := Job{
		RepositoryPath: repositoryPath,
		Response:       response,
	}

	select {
	case w.jobs <- job:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	select {
	case result := <-response:
		return result.Result, result.Err

	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (w *Worker) process(
	ctx context.Context,
	root string,
) (*Result, error) {

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// 1. Scan repository.
	scanResult, err := scanner.Scan(root)
	if err != nil {
		return nil, fmt.Errorf("scanner: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// 2. Parse source files.
	parseResult, err := parser.Parse(scanResult.Files)
	if err != nil {
		return nil, fmt.Errorf("parser: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// 3. Analyze Go packages.
	analysisResult, err := analyzer.Analyze(scanResult.Root)
	if err != nil {
		return nil, fmt.Errorf("analyzer: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// 4. Write output.
	err = output.Write(
		scanResult.Root,
		w.outputPath,
		analysisResult.Nodes,
		analysisResult.Edges,
	)
	if err != nil {
		return nil, fmt.Errorf("output: %w", err)
	}

	return &Result{
		Repository: scanResult,
		Parsing:    parseResult,
		Analysis:   analysisResult,
	}, nil
}
