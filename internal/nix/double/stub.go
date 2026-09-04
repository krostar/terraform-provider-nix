// Package double provides configurable test doubles for nix.Client.
package double

import (
	"context"

	"github.com/krostar/terraform-provider-nix/internal/nix"
)

// Stub is a configurable nix.Client test double.
//
// Every method's outputs are queued: supplying an option multiple times grows the queue,
// and successive calls to a method consume successive queued outputs.
// Once the queue is exhausted a method returns its zero-value output.
type Stub struct {
	o stubOptions

	calls struct { //nolint:revive // nested-structs: internal, avoids package-level type pollution
		evaluate int
		build    int
		copy     int
		verify   int
	}
}

// NewStub returns a Stub configured with opts.
func NewStub(opts ...StubOption) *Stub {
	var o stubOptions
	for _, opt := range opts {
		opt(&o)
	}

	return &Stub{o: o}
}

// Evaluate implements nix.Client.
func (s *Stub) Evaluate(_ context.Context, req nix.EvaluateRequest, dest any) error {
	i := s.calls.evaluate
	s.calls.evaluate++

	if fn := optionsGetItemOrZeroValue(s.o.evaluateFuncs, i); fn != nil {
		return fn(req, dest)
	}

	return nil
}

// Build implements nix.Client.
func (s *Stub) Build(_ context.Context, _ nix.BuildRequest) (*nix.BuildResult, error) {
	i := s.calls.build
	s.calls.build++

	return optionsGetItemOrZeroValue(s.o.buildResults, i), optionsGetItemOrZeroValue(s.o.buildErrs, i)
}

// Copy implements nix.Client.
func (s *Stub) Copy(_ context.Context, _ nix.CopyRequest) error {
	i := s.calls.copy
	s.calls.copy++

	return optionsGetItemOrZeroValue(s.o.copyErrs, i)
}

// VerifyStorePath implements nix.Client.
func (s *Stub) VerifyStorePath(_ context.Context, _ nix.VerifyStorePathRequest) (bool, error) {
	i := s.calls.verify
	s.calls.verify++

	return optionsGetItemOrZeroValue(s.o.verifyResults, i), optionsGetItemOrZeroValue(s.o.verifyErrs, i)
}
