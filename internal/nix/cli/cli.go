// Package cli implements nix.Client by shelling out to the nix command-line interface.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/krostar/terraform-provider-nix/internal/nix"
)

type nixCLIClient struct {
	binPath                   string
	extraExperimentalFeatures []string
	nixIsLix                  bool
}

// Config configures the nix CLI implementation.
type Config struct {
	// BinPath is the path to the nix binary. Defaults to "nix" (looked up on PATH).
	BinPath string
	// ExtraExperimentalFeatures are appended to the always-enabled "nix-command" and "flakes".
	ExtraExperimentalFeatures []string
}

// New creates a new nix implementation backed by the nix command line interface.
// It probes the nix binary once (via "nix --version") to detect whether it is Lix or Nix.
func New(cfg Config) (nix.Client, error) {
	if cfg.BinPath == "" {
		cfg.BinPath = "nix"
	}

	cli := &nixCLIClient{
		binPath: cfg.BinPath,
		extraExperimentalFeatures: append(
			[]string{"nix-command", "flakes"},
			cfg.ExtraExperimentalFeatures...,
		),
	}

	if err := cli.detectLix(); err != nil {
		return nil, fmt.Errorf("unable to detect if nix is lix: %w", err)
	}

	return cli, nil
}

// Evaluate runs "nix eval" on the request's installable and decodes the JSON result into dest.
func (cli *nixCLIClient) Evaluate(ctx context.Context, req nix.EvaluateRequest, dest any) error {
	if req.Installable.String() == "" {
		return errors.New("invalid request: installable must be provided")
	}

	args := []string{"--json"}
	if req.ApplyFunc != "" {
		args = append(args, "--apply", req.ApplyFunc)
	}

	if req.Impure {
		args = append(args, "--impure")
	}

	if req.ReadOnly {
		args = append(args, "--read-only")
	}

	installableArgs, err := installableToArgs(req.Installable)
	if err != nil {
		return fmt.Errorf("unable to map installable to args: %w", err)
	}

	args = append(args, installableArgs...)

	return cli.runNixCmd(ctx, dest, nil, "eval", args...)
}

// Build runs "nix build" on the request's installable and returns the resulting derivation and its
// outputs. A dry-run computes them without realizing the outputs.
func (cli *nixCLIClient) Build(ctx context.Context, req nix.BuildRequest) (*nix.BuildResult, error) {
	if req.Installable.String() == "" {
		return nil, errors.New("invalid request: installable must be provided")
	}

	args := []string{"--no-link", "--json"}
	if req.DryRun {
		args = append(args, "--dry-run")
	}

	installableArgs, err := installableToArgs(req.Installable)
	if err != nil {
		return nil, fmt.Errorf("unable to map installable to args: %w", err)
	}

	args = append(args, installableArgs...)

	var output []cmdBuildOutput
	if err := cli.runNixCmd(ctx, &output, nil, "build", args...); err != nil {
		return nil, err
	}

	switch len(output) {
	case 1:
		result := output[0].dto()
		return &result, nil
	case 0:
		return nil, fmt.Errorf("no derivation built for installable %q", req.Installable)
	default:
		return nil, fmt.Errorf("unhandled: found more than one derivation for installable %q", req.Installable)
	}
}

// Copy runs "nix copy" to transfer the requested installables' closures between the source and destination stores.
func (cli *nixCLIClient) Copy(ctx context.Context, req nix.CopyRequest) error {
	var args []string

	if req.SubstituteOnDestination {
		args = append(args, "--substitute-on-destination")
	}

	if !req.CheckSignatures {
		args = append(args, "--no-check-sigs")
	}

	if req.ApplyOnDerivation {
		args = append(args, "--derivation")
	}

	if req.FromStore != nil {
		args = append(args, "--from", storeTargetToArg(req.FromStore))
	}

	if req.ToStore != nil {
		args = append(args, "--to", storeTargetToArg(req.ToStore))
	}

	installablesArgs, err := installableToArgs(req.Installables...)
	if err != nil {
		return fmt.Errorf("unable to map installables to args: %w", err)
	}

	args = append(args, installablesArgs...)

	var env []string
	if len(req.SSHParameters) != 0 {
		env = append(env, "NIX_SSHOPTS="+strings.Join(req.SSHParameters, " "))
	}

	return cli.runNixCmd(ctx, nil, env, "copy", args...)
}

// VerifyStorePath runs "nix path-info" against the target store and reports whether every requested
// installable is present and valid there. Lix and upstream Nix emit different JSON shapes.
func (cli *nixCLIClient) VerifyStorePath(ctx context.Context, req nix.VerifyStorePathRequest) (bool, error) {
	if len(req.Installables) == 0 {
		return false, errors.New("invalid request: at least one installable must be provided")
	}

	var (
		output interface{ Valid() bool }
		args   []string
	)

	if cli.nixIsLix {
		output = new(cmdPathInfoLixOutputs)
		args = []string{"--json"}
	} else {
		output = new(cmdPathInfoNixOutputs)
		args = []string{"--json", "--json-format", "1"}
	}

	if err := cli.runNixCmdPathInfo(ctx, output, req, args...); err != nil {
		return false, err
	}

	return output.Valid(), nil
}

func (cli *nixCLIClient) runNixCmdPathInfo(ctx context.Context, output any, req nix.VerifyStorePathRequest, args ...string) error {
	if req.ApplyOnDerivation {
		args = append(args, "--derivation")
	}

	if req.Store != nil {
		args = append(args, "--store", storeTargetToArg(req.Store))
	}

	installableArgs, err := installableToArgs(req.Installables...)
	if err != nil {
		return fmt.Errorf("unable to map installables to args: %w", err)
	}

	args = append(args, installableArgs...)

	var env []string
	if len(req.SSHParameters) != 0 {
		env = append(env, "NIX_SSHOPTS="+strings.Join(req.SSHParameters, " "))
	}

	return cli.runNixCmd(ctx, &output, env, "path-info", args...)
}

// runNixCmd executes a nix subcommand. Every value is passed as a distinct argv element (no
// shell is involved), so callers never need to quote or escape installables, store URLs, or
// expressions. subcommand may contain several space-separated tokens (e.g. "derivation show").
// When dest is non-nil, the command's stdout is JSON-decoded into it.
func (cli *nixCLIClient) runNixCmd(ctx context.Context, dest any, additionalEnv []string, subcommand string, args ...string) error {
	subcommands := strings.Fields(subcommand)

	argv := make([]string, 0, len(args)+len(subcommands)+4)
	argv = append(argv, "--extra-experimental-features", strings.Join(cli.extraExperimentalFeatures, " "))
	argv = append(argv, subcommands...)
	argv = append(argv, "--no-update-lock-file", "--no-write-lock-file")
	argv = append(argv, args...)

	cmd := exec.CommandContext(ctx, cli.binPath, argv...) //nolint:gosec // arguments are provider-controlled nix CLI flags/installables, not arbitrary shell input, and are passed as distinct argv elements (no shell).

	cmd.Env = append(os.Environ(), additionalEnv...)

	var stdout, stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("unable to execute command %q: %w (stderr = %s)", cli.binPath+" "+strings.Join(argv, " "), err, stderr.String())
	}

	if dest != nil {
		if err := json.NewDecoder(&stdout).Decode(dest); err != nil {
			return fmt.Errorf("unable to parse json output: %w", err)
		}
	}

	return nil
}

func (cli *nixCLIClient) detectLix() error {
	out, err := exec.Command(cli.binPath, "--version").Output() //nolint:gosec,noctx // fast command with static list of arguments
	if err != nil {
		return fmt.Errorf("unable to check nix version: %w", err)
	}

	// "nix --version" prints e.g. "nix (Lix, like Nix) 2.95.2" or "nix (Nix) 2.34.8+1".
	cli.nixIsLix = bytes.HasPrefix(out, []byte("nix (Lix, like Nix)"))
	return nil
}
