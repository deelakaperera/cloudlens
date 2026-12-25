package ui

import (
	"github.com/derailed/tview"
	"github.com/gdamore/tcell/v2"
)

// LogoSmall cls small log.
var LogoSmall = []string{
	`_________ .__       `,
	`\_   ___ \|  |   ______`,
	`/    \  \/|  |  /  ___/`,
	`\     \___|  |__\___ \ `,
	` \______  /____/____  >`,
	`        \/          \/ `,
}

// LogoBig cls big logo for splash page.
var LogoBig = []string{
	`█▀▀ █   █▀▀█ █  █ █▀▀▄ █   █▀▀ █▀▀▄ █▀▀`,
	`█   █   █  █ █  █ █  █ █   █▀▀ █  █ ▀▀█`,
	`▀▀▀ ▀▀▀ ▀▀▀▀  ▀▀▀ ▀▀▀  ▀▀▀ ▀▀▀ ▀  ▀ ▀▀▀`,
}

// LogoBrand is the Advanced Tech badge drawn at the top-left of LogoSmall.
var LogoBrand = []string{
	`ADVANCED`,
	`    TECH`,
}

const (
	// logoSmallX and logoSmallY offset LogoSmall from the badge's top-left.
	logoSmallX = 8
	logoSmallY = 1

	// LogoWidth is the header width the logo needs, including a right margin.
	LogoWidth = logoSmallX + 23 + 1
	// LogoHeight is the header height the logo needs.
	LogoHeight = logoSmallY + 6
)

// Logo draws the brand badge with the cls logo in front of it.
type Logo struct {
	*tview.Box
}

// NewLogo returns the header logo.
func NewLogo() *Logo {
	return &Logo{Box: tview.NewBox()}
}

// Draw paints the badge first and LogoSmall over it, so any cell both use
// shows cls.
func (l *Logo) Draw(screen tcell.Screen) {
	l.Box.DrawForSubclass(screen, l)
	x, y, w, h := l.GetInnerRect()
	bg := tcell.StyleDefault.Background(l.GetBackgroundColor())
	brand := bg.Foreground(tcell.ColorWhite).Bold(true).Italic(true)
	cls := bg.Foreground(tcell.ColorOrange)

	put := func(lines []string, dx, dy int, style tcell.Style) {
		for row, line := range lines {
			if dy+row >= h {
				return
			}
			col := 0
			for _, r := range line {
				if dx+col >= w {
					break
				}
				if r != ' ' {
					screen.SetContent(x+dx+col, y+dy+row, r, nil, style)
				}
				col++
			}
		}
	}
	put(LogoBrand, 0, 0, brand)
	put(LogoSmall, logoSmallX, logoSmallY, cls)
}
