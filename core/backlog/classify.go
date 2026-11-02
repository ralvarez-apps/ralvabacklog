package backlog

import "go.ralvarez.dev/corekit"

// classifier maps the library's typed errors to the transport-neutral kinds of
// corekit. Every transport (CLI exit codes, MCP tool results) reads the same table.
var classifier = corekit.NewClassifier(
	corekit.Rule{Is: ErrRootNotFound, Kind: corekit.KindNotFound},
	corekit.Rule{Is: ErrItemNotFound, Kind: corekit.KindNotFound},
	corekit.Rule{Is: ErrInvalidTransition, Kind: corekit.KindPrecondition},
	corekit.Rule{Is: ErrRootNotEmpty, Kind: corekit.KindPrecondition},
	corekit.Rule{Is: ErrDuplicateID, Kind: corekit.KindConflict},
	corekit.Rule{Is: ErrInvalidFrontmatter, Kind: corekit.KindInvalid},
	corekit.Rule{Is: ErrUnknownSection, Kind: corekit.KindInvalid},
	corekit.Rule{Is: ErrUnknownBlocker, Kind: corekit.KindInvalid},
	corekit.Rule{Is: ErrUnexpectedEntry, Kind: corekit.KindInvalid},
	corekit.Rule{Is: ErrLockTimeout, Kind: corekit.KindUnavailable},
)

// Classify returns err as a corekit typed error when a rule matches, and err
// unchanged otherwise. Use corekit.KindOf on the result to read the kind.
func Classify(err error) error {
	return classifier.Wrap(err)
}
