package double

import (
	"github.com/krostar/terraform-provider-nix/internal/nix"
)

type stubOptions struct {
	evaluateFuncs []func(nix.EvaluateRequest, any) error
	buildResults  []*nix.BuildResult
	buildErrs     []error
	copyErrs      []error
	verifyResults []bool
	verifyErrs    []error
}

// StubOption configures a Stub.
type StubOption func(*stubOptions)

// StubWithEvaluateOutput queues one Evaluate behavior. fn receives the request and the destination
// to decode into, and returns the error Evaluate reports; a nil fn is a no-op success.
func StubWithEvaluateOutput(fn func(nix.EvaluateRequest, any) error) StubOption {
	return func(o *stubOptions) { o.evaluateFuncs = append(o.evaluateFuncs, fn) }
}

// StubWithBuildOutput queues one Build output.
func StubWithBuildOutput(result *nix.BuildResult, err error) StubOption {
	return func(o *stubOptions) {
		o.buildResults = append(o.buildResults, result)
		o.buildErrs = append(o.buildErrs, err)
	}
}

// StubWithCopyOutput queues one Copy output.
func StubWithCopyOutput(err error) StubOption {
	return func(o *stubOptions) { o.copyErrs = append(o.copyErrs, err) }
}

// StubWithVerifyStorePathOutput queues one VerifyStorePath output.
func StubWithVerifyStorePathOutput(valid bool, err error) StubOption {
	return func(o *stubOptions) {
		o.verifyResults = append(o.verifyResults, valid)
		o.verifyErrs = append(o.verifyErrs, err)
	}
}

// optionsGetItemOrZeroValue returns the i-th element of s, or the zero value of T when i is out
// of range (including an empty slice). Calls past the end of a queue therefore
// receive the return type's default value.
func optionsGetItemOrZeroValue[T any](s []T, i int) T {
	if i < 0 || i >= len(s) {
		return *new(T)
	}

	return s[i]
}
