package main

import (
	"context"
	"errors"
	"testing"
)

func TestTerraformFailureExitCode(t *testing.T) {
	tests := []struct {
		name   string
		stage  string
		output string
		err    error
		want   int
	}{
		{
			name:   "blocked provider communication",
			stage:  "test",
			output: `Failed to load plugin schemas: could not load schema for provider registry.terraform.io/huaweicloud/hcs: Plugin did not respond`,
			err:    errors.New("exit status 1"),
			want:   2,
		},
		{
			name:   "provider schema startup failure",
			stage:  "validate",
			output: `failed to retrieve schema from provider "registry.terraform.io/huaweicloud/hcs": The plugin encountered an error`,
			err:    errors.New("exit status 1"),
			want:   2,
		},
		{
			name:   "dependency lock conflict",
			stage:  "init",
			output: `Inconsistent dependency lock file: provider version constraints are incompatible`,
			err:    errors.New("exit status 1"),
			want:   1,
		},
		{
			name:  "readonly dependency lock conflict",
			stage: "init",
			output: `Initializing provider plugins...
Error: Provider dependency changes detected
Changes to the required provider dependencies were detected, but the lock file is read-only.`,
			err:  errors.New("exit status 1"),
			want: 1,
		},
		{
			name:   "project init error",
			stage:  "init",
			output: `Error: Invalid provider configuration`,
			err:    errors.New("exit status 1"),
			want:   1,
		},
		{
			name:  "structured assertion summary wins over provider text",
			stage: "test",
			output: `{"type":"diagnostic","diagnostic":{
				"summary":"Test assertion failed",
				"detail":"the provider server value is part of this assertion message"
			}}`,
			err:  errors.New("exit status 1"),
			want: 1,
		},
		{
			name:  "structured validation summary wins over provider text",
			stage: "validate",
			output: `{"valid":false,"diagnostics":[{
				"summary":"Unsupported argument",
				"detail":"provider server is not a valid argument for this resource"
			}]}`,
			err:  errors.New("exit status 1"),
			want: 1,
		},
		{
			name:   "test assertion",
			stage:  "test",
			output: `Test assertion failed: security group ID did not match`,
			err:    errors.New("exit status 1"),
			want:   1,
		},
		{
			name:   "provider timeout",
			stage:  "init",
			output: `Still creating provider process...`,
			err:    context.DeadlineExceeded,
			want:   2,
		},
		{
			name:  "terraform launch failure",
			stage: "init",
			err:   errors.New(`exec: "terraform": executable file not found`),
			want:  2,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := terraformFailureExitCode(tc.stage, []byte(tc.output), tc.err); got != tc.want {
				t.Fatalf("exit code %d, want %d", got, tc.want)
			}
		})
	}
}
