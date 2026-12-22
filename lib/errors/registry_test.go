package errors

import (
	"sync"
	"testing"

	"github.com/coinbase/rosetta-sdk-go/types"
	"github.com/stretchr/testify/assert"
)

func TestErrorRegistryIgnoresDuplicatesAndSealedAdds(t *testing.T) {
	r := &errorRegistry{
		mu:     new(sync.RWMutex),
		errors: make(map[int32]*types.Error),
	}
	orig := &Error{rosErr: &types.Error{Code: 100, Message: "original"}}
	dup := &Error{rosErr: &types.Error{Code: 100, Message: "overwritten"}}
	afterSeal := &Error{rosErr: &types.Error{Code: 200, Message: "after seal"}}

	r.add(orig)
	r.add(dup)
	assert.Equal(t, "original", r.errors[100].Message, "duplicate registration must not overwrite existing error")

	r.seal()
	r.add(afterSeal)
	assert.NotContains(t, r.errors, int32(200), "sealed registry must ignore new error registrations")
}
