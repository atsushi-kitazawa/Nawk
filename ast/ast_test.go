package ast

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTest(t *testing.T) {
	got := test()
	assert.Equal(t, "ast test", got, "not match")
}
