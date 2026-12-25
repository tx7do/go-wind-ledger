package data

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"go-wind-ledger/app/core/service/internal/data/ent/usercredential"
)

func TestUserCredentialRepo_PrepareCredentialGuards(t *testing.T) {
	repo := &UserCredentialRepo{}
	hashType := usercredential.CredentialTypePasswordHash

	_, err := repo.prepareCredential(nil, "secret")
	assert.Error(t, err)

	_, err = repo.prepareCredential(&hashType, "")
	assert.Error(t, err)
}
