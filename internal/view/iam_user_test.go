package view

import (
	"testing"

	"github.com/one2nc/cloudlens/internal/ui"
	"github.com/stretchr/testify/assert"
)

func TestNewIamUser(t *testing.T) {
	iamu := NewIAMU("iam:u")
	assert.Nil(t, iamu.Init(makeCtx()))
	assert.Equal(t, "iam:u", iamu.Name())
	assert.Equal(t, 9, len(iamu.Hints()))
	assert.Equal(t, "Managed Policies", iamu.Actions()[ui.KeyShiftP].Description)
}
