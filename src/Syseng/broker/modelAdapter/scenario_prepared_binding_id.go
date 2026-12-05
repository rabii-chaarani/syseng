package modeladapter

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
)

func newPreparedBindingID(existing map[string]preparedScenario) (string, error) {
	for attempts := 0; attempts < 3; attempts++ {
		var raw [32]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return "", err
		}
		identity := hex.EncodeToString(raw[:])
		if _, exists := existing[identity]; !exists {
			return identity, nil
		}
	}
	return "", errors.New("could not create a unique scenario preparation binding")
}
