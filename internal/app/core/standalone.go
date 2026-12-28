package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

const (
	// standaloneName is the environment of a run described on the command line.
	standaloneName = "command line"
	uncheckedNote  = "citations cannot be checked without the sources, so every assertion is labelled " +
		string(knowledge.LabelNeedsReview)
)

// needSources are the findings that only mean the sources are not here.
var needSources = []string{
	scenario.CodeUnknownOperation, scenario.CodeUnknownFact, scenario.CodeMismatch,
	scenario.CodeUnbacked, scenario.CodeUnknownField, scenario.CodeConstraint,
}

// standalone reads what a run of a file needs (AC-SC-9). Nothing is registered
// and nothing is sent. The address policy is that of any environment that was
// not given permission: this machine only, and no unattended run.
func (s *Service) standalone(ctx context.Context, target app.FileTarget) (runnable, error) {
	var none runnable
	if err := ctx.Err(); err != nil {
		return none, wrap(err)
	}
	env := config.Environment{BaseURL: target.BaseURL, Vars: target.Vars}
	if target.Token != "" {
		if !strings.HasPrefix(target.Token, "env:") || !config.IsSecretReference(target.Token) {
			return none, invalid("the token must be given as env:NAME", "put the token in an environment variable")
		}
		env.Auth = config.Auth{Type: config.AuthBearer, Token: target.Token}
	}
	// The message of Validate never repeats a configured value.
	if err := env.Validate(); err != nil {
		return none, invalid(err.Error(), "give secrets as env:NAME")
	}
	data, err := readScenarioFile(target.File)
	if err != nil {
		return none, wrap(err)
	}
	doc, err := scenario.Decode(target.File, data)
	if err != nil {
		return none, wrap(err)
	}
	report := doc.Validate(scenario.NewFacts(nil))
	issues := append(report.Issues, doc.CheckEnvironment(standaloneName, declaredNames(env))...)
	for _, issue := range issues {
		if issue.Severity == scenario.SeverityError && !slices.Contains(needSources, issue.Code) {
			return none, failure(app.CodeValidationFailed,
				fmt.Sprintf("line %d: %s", issue.Line, issue.Message), "correct the file, or give the value with --var")
		}
	}
	for i := range report.Labels {
		report.Labels[i].Label = knowledge.LabelNeedsReview
	}
	file := scenario.File{ID: doc.Scenario.ID, Path: target.File, Data: data, Hash: scenario.Hash(data), Document: doc}
	return runnable{w: workspace{facts: scenario.NewFacts(nil)}, file: file, report: report, env: env}, nil
}

// readScenarioFile reads a regular file of at most the size of a scenario.
func readScenarioFile(path string) (data []byte, err error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("read scenario: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, invalid(path+" is not a file", "give a scenario file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read scenario: %w", err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	return io.ReadAll(io.LimitReader(f, scenario.MaxFileSize+1))
}
