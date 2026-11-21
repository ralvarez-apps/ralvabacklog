package portal

import (
	"slices"
	"testing"
)

// contractKeys is the property list of the `Item` component of ralvadocket's
// OpenAPI contract, copied by hand from
// ralvadocket/contracts/openapi/openapi.yaml (`components.schemas.Item`).
//
// The copy is the point: the wire model here is a duplicate of that contract
// (ADR 0010), so a field added on either side must be added here too, in the
// same change. The test fails loudly instead of the portal rejecting a
// snapshot.
var contractKeys = []string{
	"id",
	"project",
	"title",
	"priority",
	"section",
	"state",
	"resolution",
	"path",
	"topics",
	"blocked_by",
	"related",
	"body",
	"blocked",
	"created_at",
	"done_at",
}

// TestItemMatchesTheContract checks the wire shape of Item against the
// contract's property list in both directions: a field the struct drops or one
// it invents both fail.
func TestItemMatchesTheContract(t *testing.T) {
	t.Parallel()
	got := fieldNames(fields(t, Item{}))
	want := slices.Clone(contractKeys)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("Item keys %v do not match the contract %v", got, want)
	}
}
