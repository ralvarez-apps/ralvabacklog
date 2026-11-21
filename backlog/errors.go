package backlog

import "errors"

// Typed errors of the library. The core, the CLI, and the MCP all return them,
// so compare with errors.Is, never by text.
var (
	ErrRootNotFound       = errors.New("backlog: root not found")
	ErrItemNotFound       = errors.New("backlog: item not found")
	ErrInvalidTransition  = errors.New("backlog: invalid transition")
	ErrInvalidFrontmatter = errors.New("backlog: invalid frontmatter")
	ErrUnknownSection     = errors.New("backlog: unknown section")
	ErrUnknownBlocker     = errors.New("backlog: unknown blocker")
	ErrDuplicateID        = errors.New("backlog: duplicate id")
	ErrLockTimeout        = errors.New("backlog: lock timeout")

	// ErrUnexpectedEntry is a file or folder in the backlog root that is neither project.md, the lock, nor a state
	// folder.
	ErrUnexpectedEntry = errors.New("backlog: unexpected entry in root")
	// ErrRootNotEmpty is a migration target that already holds a project or items.
	ErrRootNotEmpty = errors.New("backlog: root is not empty")
)
