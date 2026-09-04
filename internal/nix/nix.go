// Package nix defines the interface and value types for driving nix operations.
package nix

import (
	"context"
)

// Client is the primary interface for Nix operations.
type Client interface {
	// Evaluate evaluates a Nix expression or installable.
	// It accepts a destination 'dest' for decoding the JSON output.
	Evaluate(ctx context.Context, req EvaluateRequest, dest any) error

	// Build builds a derivation and returns its outputs.
	Build(ctx context.Context, req BuildRequest) (*BuildResult, error)

	// Copy copies store paths between Nix stores.
	Copy(ctx context.Context, req CopyRequest) error

	// VerifyStorePath checks that every requested store path exists and is valid in the store.
	// It returns true when all installables are valid.
	VerifyStorePath(ctx context.Context, req VerifyStorePathRequest) (bool, error)
}

type (
	// EvaluateRequest represents parameters for evaluating a Nix expression.
	EvaluateRequest struct {
		Installable Installable
		ApplyFunc   string
		Impure      bool
		ReadOnly    bool
	}

	// BuildRequest represents parameters for building a Nix derivation.
	BuildRequest struct {
		Installable Installable
		DryRun      bool
	}

	// BuildResult contains the outputs of a successful Nix build.
	BuildResult struct {
		Derivation StorePath            // The derivation store path (.drv file).
		Outputs    map[string]StorePath // Map of output names to their store paths.
	}

	// CopyRequest represents parameters for copying store paths between stores.
	CopyRequest struct {
		Installables []Installable // The installables to copy.

		FromStore *StoreTarget // Source store (nil means local store).
		ToStore   *StoreTarget // Destination store (nil means local store).

		ApplyOnDerivation       bool     // Copy the derivation instead of its outputs.
		SubstituteOnDestination bool     // Allow substitution on the destination store.
		CheckSignatures         bool     // Verify signatures of copied paths.
		SSHParameters           []string // Additional SSH options for remote operations.
	}

	// VerifyStorePathRequest represents parameters for verifying store paths.
	VerifyStorePathRequest struct {
		Installables      []Installable // The installables to verify (all must be valid).
		Store             *StoreTarget  // The store to check (nil means local store).
		ApplyOnDerivation bool          // Verify the derivation instead of its outputs.
		SSHParameters     []string      // Additional SSH options for remote store operations.
	}
)

// StorePath represents a purely realized path in the /nix/store.
// Example: /nix/store/...-hello-2.10
type StorePath string

// String returns the store path as a plain string.
func (p StorePath) String() string { return string(p) }

// Installable represents a flake ref, file path, store path, or attribute path.
// Example: "nixpkgs#hello" or "./."
type Installable struct {
	raw string
	typ InstallableType
}

// InstallableType is the kind of an Installable, determining how it is passed to nix.
type InstallableType string

// The kinds of installable nix understands.
const (
	InstallableTypeFlakeOutput InstallableType = "flake-output"
	InstallableTypeFile        InstallableType = "file"
	InstallableTypeStorePath   InstallableType = "store-path"
	InstallableTypeExpression  InstallableType = "expression"
)

// InstallableFlakeOutput builds an installable from a flake output reference (e.g. "nixpkgs#hello").
func InstallableFlakeOutput(output string) Installable {
	return Installable{raw: output, typ: InstallableTypeFlakeOutput}
}

// InstallableFile builds an installable from a nix file path (passed via --file).
func InstallableFile(file string) Installable {
	return Installable{raw: file, typ: InstallableTypeFile}
}

// InstallableStorePath builds an installable from a direct store path.
func InstallableStorePath(path string) Installable {
	return Installable{raw: path, typ: InstallableTypeStorePath}
}

// InstallableExpression builds an installable from a raw nix expression (passed via --expr).
func InstallableExpression(expr string) Installable {
	return Installable{raw: expr, typ: InstallableTypeExpression}
}

// String returns the raw installable value.
func (i Installable) String() string { return i.raw }

// Type returns the kind of the installable.
func (i Installable) Type() InstallableType { return i.typ }

// StoreTarget represents a remote Nix store accessed via SSH, or any store by raw URL.
type StoreTarget struct {
	// URL, when set, is used verbatim (any nix store, e.g. "file:///var/cache", "s3://bucket").
	// When empty, an ssh-ng:// (or ssh://) URL is built from the fields below.
	URL string

	UseLegacyProtocol bool   // Use the legacy SSH protocol instead of the newer SSH-NG protocol.
	User              string // SSH username for remote connection.
	Hostname          string // Hostname or IP address of the remote store.
	KeyPath           string // Path to SSH private key file.
	Compress          *bool  // Enable SSH compression for data transfer.
	MaxConnections    int64  // Maximum number of concurrent SSH connections.
	Trusted           *bool  // Whether the remote store is trusted.
	RemoteProgram     string // Path to the nix-daemon or nix-store program on the remote host.
}
