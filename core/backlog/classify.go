package backlog

import "go.ralva.dev/lib/errkind"

// classifier maps the library's typed errors to the transport-neutral kinds of
// errkind. Every transport (CLI exit codes, MCP tool results) reads the same table.
var classifier = errkind.NewClassifier(
	errkind.Rule{Is: ErrRootNotFound, Kind: errkind.KindNotFound},
	errkind.Rule{Is: ErrItemNotFound, Kind: errkind.KindNotFound},
	errkind.Rule{Is: ErrInvalidTransition, Kind: errkind.KindPrecondition},
	errkind.Rule{Is: ErrRootNotEmpty, Kind: errkind.KindPrecondition},
	errkind.Rule{Is: ErrDuplicateID, Kind: errkind.KindConflict},
	errkind.Rule{Is: ErrInvalidFrontmatter, Kind: errkind.KindInvalid},
	errkind.Rule{Is: ErrUnknownSection, Kind: errkind.KindInvalid},
	errkind.Rule{Is: ErrUnknownBlocker, Kind: errkind.KindInvalid},
	errkind.Rule{Is: ErrUnexpectedEntry, Kind: errkind.KindInvalid},
	errkind.Rule{Is: ErrLockTimeout, Kind: errkind.KindUnavailable},
)

// Classify returns err as a corekit typed error when a rule matches, and err
// unchanged otherwise. Use errkind.KindOf on the result to read the kind.
func Classify(err error) error {
	return classifier.Wrap(err)
}
