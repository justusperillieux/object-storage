package memory_test

import (
	"testing"

	objectstore "github.com/justusperillieux/object-storage"
	"github.com/justusperillieux/object-storage/backend/memory"
	"github.com/justusperillieux/object-storage/storetest"
)

// FR-OBJ-11
func TestStoreContract(t *testing.T) {
	storetest.Run(t, func(*testing.T) objectstore.MultipartStore {
		return memory.New()
	})
}
