package portal

// Visibility says how much of a project may leave the machine. It is the
// decision recorded as Q31 in the unification design: a project is pushed whole,
// or with titles only, never with bodies it was not cleared to send.
type Visibility string

const (
	// VisibilityFull sends the whole item, body included. It is the default.
	VisibilityFull Visibility = "full"
	// VisibilityTitlesOnly sends every field but the body, so a private project
	// can be indexed without its content leaving the repo.
	VisibilityTitlesOnly Visibility = "titles-only"
)

// String returns the value as the config file and the CLI spell it.
func (v Visibility) String() string { return string(v) }

// Valid reports whether the value is one of the two the wire knows.
func (v Visibility) Valid() bool {
	return v == VisibilityFull || v == VisibilityTitlesOnly
}
