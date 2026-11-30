package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func (r *report) fail(err error, code int) int {
	r.Status = "failed"
	r.Detail = err.Error()
	return code
}
func validateProject(root, project, output string, r *report) (code int) {
	r.Stage = "workspace"
	if output == "" {
		output = os.TempDir()
	}
	output, err := filepath.Abs(output)
	if err != nil {
		return r.fail(err, 2)
	}
	if err = os.MkdirAll(output, 0700); err != nil {
		return r.fail(err, 2)
	}
	dir, err := os.MkdirTemp(output, "hcs-run-")
	if err != nil {
		return r.fail(err, 2)
	}
	r.Report = filepath.Join(dir, "report.json")
	defer func() {
		data, err := json.MarshalIndent(r, "", "  ")
		if err == nil {
			err = os.WriteFile(r.Report, data, 0600)
		}
		if err != nil {
			code = r.fail(err, 2)
		}
	}()
	work, err := os.MkdirTemp("", "hcs-project-")
	if err != nil {
		return r.fail(err, 2)
	}
	defer os.RemoveAll(work)
	r.Stage = "preflight"
	r.Expected, err = prepareProject(project, work)
	if err != nil {
		return r.fail(err, 1)
	}
	if err = stageProviderLock(root, project, work); err != nil {
		return r.fail(err, 1)
	}
	r.Stage = "integrity"
	rt, err := loadRuntime(root)
	if err != nil {
		return r.fail(err, 2)
	}
	if err = rt.configure(work); err != nil {
		return r.fail(err, 2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	stages := [][]string{
		{"fmt", "-check", "-recursive", "-diff", "-no-color"},
		{"init", "-backend=false", "-input=false", "-no-color"},
		{"validate", "-json"},
		{"test", "-json", "-no-color"},
	}
	for _, args := range stages {
		r.Stage = args[0]
		data, execErr := rt.exec(ctx, work, args...)
		if err = os.WriteFile(filepath.Join(dir, r.Stage+".out"), data, 0600); err != nil {
			return r.fail(err, 2)
		}
		if ctx.Err() != nil {
			return r.fail(ctx.Err(), 2)
		}
		switch r.Stage {
		case "validate":
			var v struct {
				Valid       bool
				Diagnostics []json.RawMessage
			}
			if err = json.Unmarshal(data, &v); err != nil {
				if execErr != nil {
					return r.fail(execErr, 2)
				}
				return r.fail(err, 2)
			}
			r.Diagnostics = v.Diagnostics
			if !v.Valid {
				return r.fail(fmt.Errorf("Terraform validation failed"), 1)
			}
		case "test":
			if err = readTestEvents(data, r); err != nil {
				if execErr != nil {
					return r.fail(execErr, 1)
				}
				return r.fail(err, 1)
			}
		}
		if execErr != nil {
			if r.Stage == "init" {
				return r.fail(execErr, 2)
			}
			return r.fail(execErr, 1)
		}
	}
	r.Status = "passed"
	return 0
}
func readTestEvents(data []byte, r *report) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	summaries := 0
	for {
		var event struct {
			Type       string
			Diagnostic json.RawMessage
			Summary    struct {
				Status                           string
				Passed, Failed, Errored, Skipped int
			} `json:"test_summary"`
		}
		err := dec.Decode(&event)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if event.Type == "diagnostic" {
			r.Diagnostics = append(r.Diagnostics, event.Diagnostic)
		}
		if event.Type == "test_summary" {
			summaries++
			r.Passed = event.Summary.Passed
			if event.Summary.Status != "pass" || event.Summary.Failed+event.Summary.Errored+event.Summary.Skipped != 0 {
				return fmt.Errorf("mock plans did not all pass")
			}
		}
	}
	if summaries != 1 || r.Passed != r.Expected {
		return fmt.Errorf("expected %d passing mock plans, observed %d", r.Expected, r.Passed)
	}
	return nil
}
