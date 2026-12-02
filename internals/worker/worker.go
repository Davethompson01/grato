package worker

import (
	"context"
	"fmt"

	"github.com/Davethompson01/grato.git/internals/analyzer"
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
	jobs chan Job
}

func New() *Worker {
	return &Worker{
		jobs: make(chan Job, 10),
	}
}

func (w *Worker) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return

			case job := <-w.jobs:
				result, err := process(job.RepositoryPath)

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

func process(root string) (*Result, error) {
	scanResult, err := scanner.Scan(root)
	if err != nil {
		return nil, fmt.Errorf("scanner: %w", err)
	}

	parseResult, err := parser.Parse(scanResult.Files)
	if err != nil {
		return nil, fmt.Errorf("parser: %w", err)
	}

	analysisResult, err := analyzer.Analyze(scanResult.Root)
	if err != nil {
		return nil, fmt.Errorf("analyzer: %w", err)
	}

	return &Result{
		Repository: scanResult,
		Parsing:    parseResult,
		Analysis:   analysisResult,
	}, nil
}
