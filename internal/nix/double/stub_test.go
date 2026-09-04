package double

import (
	"errors"
	"testing"

	"github.com/krostar/test"

	"github.com/krostar/terraform-provider-nix/internal/nix"
)

func Test_Stub_Evaluate(t *testing.T) {
	errBoom := errors.New("boom")

	stub := NewStub(
		StubWithEvaluateOutput(func(_ nix.EvaluateRequest, dest any) error {
			*dest.(*string) = "decoded"
			return nil
		}),
		StubWithEvaluateOutput(func(nix.EvaluateRequest, any) error { return errBoom }),
	)

	// first output decodes into dest and reports no error
	var dest string

	got1 := stub.Evaluate(t.Context(), nix.EvaluateRequest{}, &dest)
	test.Assert(t, got1 == nil, "got %v, want nil", got1)
	test.Assert(t, dest == "decoded", "got %q, want %q", dest, "decoded")

	got2 := stub.Evaluate(t.Context(), nix.EvaluateRequest{}, nil)
	test.Assert(t, errors.Is(got2, errBoom), "got %v, want %v", got2, errBoom)

	// queue exhausted: no-op success
	got3 := stub.Evaluate(t.Context(), nix.EvaluateRequest{}, nil)
	test.Assert(t, got3 == nil, "got %v, want nil", got3)
}

func Test_Stub_Build(t *testing.T) {
	errBoom := errors.New("boom")
	result := &nix.BuildResult{}

	stub := NewStub(
		StubWithBuildOutput(result, nil),
		StubWithBuildOutput(nil, errBoom),
	)

	gotRes1, gotErr1 := stub.Build(t.Context(), nix.BuildRequest{})
	test.Assert(t, gotRes1 == result, "got %v, want %v", gotRes1, result)
	test.Assert(t, gotErr1 == nil, "got %v, want nil", gotErr1)

	gotRes2, gotErr2 := stub.Build(t.Context(), nix.BuildRequest{})
	test.Assert(t, gotRes2 == nil, "got %v, want nil", gotRes2)
	test.Assert(t, errors.Is(gotErr2, errBoom), "got %v, want %v", gotErr2, errBoom)

	// queue exhausted: returns zero values
	gotRes3, gotErr3 := stub.Build(t.Context(), nix.BuildRequest{})
	test.Assert(t, gotRes3 == nil, "got %v, want nil", gotRes3)
	test.Assert(t, gotErr3 == nil, "got %v, want nil", gotErr3)
}

func Test_Stub_Copy(t *testing.T) {
	errBoom := errors.New("boom")

	stub := NewStub(
		StubWithCopyOutput(errBoom),
		StubWithCopyOutput(nil),
	)

	got1 := stub.Copy(t.Context(), nix.CopyRequest{})
	test.Assert(t, errors.Is(got1, errBoom), "got %v, want %v", got1, errBoom)

	got2 := stub.Copy(t.Context(), nix.CopyRequest{})
	test.Assert(t, got2 == nil, "got %v, want nil", got2)

	// queue exhausted: returns zero value
	got3 := stub.Copy(t.Context(), nix.CopyRequest{})
	test.Assert(t, got3 == nil, "got %v, want nil", got3)
}

func Test_Stub_VerifyStorePath(t *testing.T) {
	errBoom := errors.New("boom")

	stub := NewStub(
		StubWithVerifyStorePathOutput(true, nil),
		StubWithVerifyStorePathOutput(false, errBoom),
	)

	gotOK1, gotErr1 := stub.VerifyStorePath(t.Context(), nix.VerifyStorePathRequest{})
	test.Assert(t, gotOK1, "got %v, want true", gotOK1)
	test.Assert(t, gotErr1 == nil, "got %v, want nil", gotErr1)

	gotOK2, gotErr2 := stub.VerifyStorePath(t.Context(), nix.VerifyStorePathRequest{})
	test.Assert(t, !gotOK2, "got %v, want false", gotOK2)
	test.Assert(t, errors.Is(gotErr2, errBoom), "got %v, want %v", gotErr2, errBoom)

	// queue exhausted: returns zero values
	gotOK3, gotErr3 := stub.VerifyStorePath(t.Context(), nix.VerifyStorePathRequest{})
	test.Assert(t, !gotOK3, "got %v, want false", gotOK3)
	test.Assert(t, gotErr3 == nil, "got %v, want nil", gotErr3)
}
