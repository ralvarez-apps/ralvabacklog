package portal

import (
	"go.ralva.dev/lib/errkind"

	portalclient "go.ralva.dev/ralvadocket/client"
)

// The stable reasons ralvadocket's client attaches to a failure. Branch on
// these, never on the message.
const (
	reasonInvalid      = "invalid"
	reasonNotFound     = "not-found"
	reasonConflict     = "conflict"
	reasonPrecondition = "precondition"
	reasonUnavailable  = "unavailable"
)

// Classify maps a portal failure to the house error vocabulary, so rdk's exit
// codes work without the CLI knowing gRPC. A refused token is unauthenticated,
// anything the same request could survive is unavailable, and an error with no
// status at all stays unknown and exits as an internal failure.
//
//nolint:wrapcheck // errkind.New is the house wrapper: it carries the cause and the kind.
func Classify(err error) error {
	if err == nil {
		return nil
	}
	switch portalclient.Reason(err) {
	case reasonInvalid:
		return errkind.New(errkind.KindInvalid, err)
	case reasonNotFound:
		return errkind.New(errkind.KindNotFound, err)
	case reasonConflict:
		return errkind.New(errkind.KindConflict, err)
	case reasonPrecondition:
		return errkind.New(errkind.KindPrecondition, err)
	case reasonUnavailable:
		return errkind.New(errkind.KindUnavailable, err)
	}
	switch {
	case portalclient.IsTokenError(err):
		return errkind.New(errkind.KindUnauthenticated, err)
	case portalclient.Retryable(err):
		return errkind.New(errkind.KindUnavailable, err)
	default:
		return err
	}
}
