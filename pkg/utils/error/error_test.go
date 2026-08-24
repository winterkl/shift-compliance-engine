package error_utils

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NewWrapLogError_Format(t *testing.T) {

	childErr := errors.New("db connection failed")

	err := NewWrapLogError("repository", "GetUser", "db.QueryRow", childErr)

	expected := "repository --> GetUser --> db.QueryRow: db connection failed"

	assert.Equal(t, expected, err.Error())
}
