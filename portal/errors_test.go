package portal

import (
	"errors"
	"testing"

	"go.ralva.dev/lib/errkind"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// failing builds the error shape the portal returns: a status with an ErrorInfo
// reason, which is what the generated client reads.
//
//nolint:wrapcheck // a gRPC status is the fixture itself; wrapping it would change what the test asserts.
func failing(code codes.Code, reason string) error {
	st := status.New(code, "boom")
	if reason == "" {
		return st.Err()
	}
	withDetails, err := st.WithDetails(&errdetails.ErrorInfo{Reason: reason})
	if err != nil {
		panic(err)
	}
	return withDetails.Err()
}

// TestClassify checks that every stable reason reaches the house kind the CLI
// already knows, so the exit code needs no gRPC switch of its own.
func TestClassify(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		err  error
		want errkind.Kind
	}{
		{"invalid", failing(codes.InvalidArgument, reasonInvalid), errkind.KindInvalid},
		{"not found", failing(codes.NotFound, reasonNotFound), errkind.KindNotFound},
		{"conflict", failing(codes.AlreadyExists, reasonConflict), errkind.KindConflict},
		{"precondition", failing(codes.FailedPrecondition, reasonPrecondition), errkind.KindPrecondition},
		{"unavailable", failing(codes.Unavailable, reasonUnavailable), errkind.KindUnavailable},
		{"token", failing(codes.Unauthenticated, ""), errkind.KindUnauthenticated},
		{"aborted", failing(codes.Aborted, ""), errkind.KindUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			kind, ok := errkind.KindOf(Classify(tc.err))
			if !ok || kind != tc.want {
				t.Fatalf("Classify = %v (kind %v, %v), want %v", Classify(tc.err), kind, ok, tc.want)
			}
		})
	}
	t.Run("nil", func(t *testing.T) {
		t.Parallel()
		if err := Classify(nil); err != nil {
			t.Errorf("Classify(nil) = %v, want nil", err)
		}
	})
	t.Run("plain error stays unclassified", func(t *testing.T) {
		t.Parallel()
		plain := errors.New("not a status")
		if got := Classify(plain); got.Error() != plain.Error() {
			t.Errorf("Classify = %v, want it unchanged", got)
		}
	})
}
