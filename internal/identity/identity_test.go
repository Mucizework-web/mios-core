package identity_test

import (
	"testing"

	"github.com/mios-platform/mios/internal/core"
	"github.com/mios-platform/mios/internal/identity"
)

func TestNew_CreatesIdentity(t *testing.T) {

	id := identity.New(
		core.Namespace("mios"),
		core.Kind("object"),
	)

	if id.ID == "" {
		t.Fatal("identity id required")
	}

	if id.Namespace != "mios" {
		t.Fatal("invalid namespace")
	}

	if id.Kind != "object" {
		t.Fatal("invalid kind")
	}

	if id.Version != 1 {
		t.Fatal("invalid version")
	}

	if id.CreatedAt.IsZero() {
		t.Fatal("created time required")
	}
}
