package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"

	authenticationV1 "go-wind-ledger/api/gen/go/authentication/service/v1"
)

func TestSetRequestOperationIdAndTenantId(t *testing.T) {
	type sampleReq struct {
		OperatorId *int64
		TenantId   *int64
	}
	tid := int64(42)
	payload := &authenticationV1.UserTokenPayload{
		UserId:   7,
		TenantId: &tid,
	}

	req := &sampleReq{}
	assert.NoError(t, setRequestOperationId(req, payload))
	assert.NoError(t, setRequestTenantId(req, payload))
	assert.NotNil(t, req.OperatorId)
	assert.Equal(t, int64(7), *req.OperatorId)
	assert.NotNil(t, req.TenantId)
	assert.Equal(t, int64(42), *req.TenantId)

	// Non-pointer and nil requests return ErrInvalidRequest instead of panicking.
	assert.ErrorIs(t, setRequestOperationId(nil, payload), ErrInvalidRequest)
	assert.ErrorIs(t, setRequestTenantId(nil, payload), ErrInvalidRequest)
	assert.ErrorIs(t, setRequestOperationId(sampleReq{}, payload), ErrInvalidRequest)
	assert.ErrorIs(t, setRequestTenantId(sampleReq{}, payload), ErrInvalidRequest)
}
