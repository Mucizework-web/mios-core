package identity

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/mios-platform/mios/internal/core"
)

func New(
	namespace core.Namespace,
	kind core.Kind,
) Identity {

	return Identity{
		ID:        core.ID(generateID()),
		Namespace: namespace,
		Kind:      kind,
		Version:   core.Version(1),
		CreatedAt: time.Now(),
	}
}

func generateID() string {

	bytes := make([]byte, 16)

	_, err := rand.Read(bytes)

	if err != nil {
		panic(err)
	}

	return hex.EncodeToString(bytes)
}
