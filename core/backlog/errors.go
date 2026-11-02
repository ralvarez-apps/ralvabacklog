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
)
