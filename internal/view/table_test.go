package view

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal/ui"
	"github.com/stretchr/testify/assert"
)

func TestTableSlashFilterBinding(t *testing.T) {
	ec2 := NewEC2("ec2")
	assert.Nil(t, ec2.Init(makeCtx()))

	a, ok := ec2.Actions()[ui.KeySlash]
	assert.True(t, ok)
	assert.Equal(t, "Filter", a.Description)
	assert.True(t, a.Visible)
}

func TestTableEscClearsActiveFilter(t *testing.T) {
	ec2 := NewEC2("ec2")
	assert.Nil(t, ec2.Init(makeCtx()))
	tb := ec2.GetTable()

	tb.filterBuff.SetText("web", "")
	tb.SetFilter("web")

	evt := tb.keyboard(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	assert.Nil(t, evt)
	assert.Equal(t, "", tb.filterBuff.GetText())
}
