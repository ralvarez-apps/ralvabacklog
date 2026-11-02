// Package backlog is the core library of the backlog: parser, validation,
// operations, and errors. The CLI, the MCP, and the portal indexer all use it,
// so it is the only component that knows the format of docs/backlog/.
//
// The signatures are the contract implemented in phase 1 of the roadmap.
// root is always the repo's docs/backlog/ folder.
package backlog

const notImplemented = "backlog: not implemented (phase 1)"

// ListProjects returns the projects declared in root/project.md.
func ListProjects(root string) ([]Project, error) {
	panic(notImplemented)
}

// ListItems returns the items in root that match f.
func ListItems(root string, f Filter) ([]Item, error) {
	panic(notImplemented)
}

// GetItem returns an item by reference.
func GetItem(root string, ref Ref) (Item, error) {
	panic(notImplemented)
}

// Check validates root. It returns every error found, joined with errors.Join.
func Check(root string) error {
	panic(notImplemented)
}

// Add creates an item in pending/ with a random id, under the write lock.
func Add(root string, in NewItem) (Item, error) {
	panic(notImplemented)
}

// Start moves an item from pending/ to active/.
func Start(root string, ref Ref) (Item, error) {
	panic(notImplemented)
}

// Done moves an item from pending/ or active/ to done/.
func Done(root string, ref Ref) (Item, error) {
	panic(notImplemented)
}

// Reopen moves an item from done/ or archive/ back to pending/ and clears its resolution.
func Reopen(root string, ref Ref) (Item, error) {
	panic(notImplemented)
}

// Archive moves an item from any state to archive/.
func Archive(root string, ref Ref) (Item, error) {
	panic(notImplemented)
}

// Drop archives an item and sets resolution: dropped.
func Drop(root string, ref Ref) (Item, error) {
	panic(notImplemented)
}

// Set changes frontmatter fields without moving the file.
func Set(root string, ref Ref, p Patch) (Item, error) {
	panic(notImplemented)
}
