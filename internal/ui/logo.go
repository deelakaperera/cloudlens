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

// LogoBrand is the Advanced Tech badge text, printed on LogoRibbon at the
// top-left of LogoSmall.
var LogoBrand = []string{
	`ADVANCED`,
	`    TECH`,
}

// LogoRibbon is the badge's background: a band with swallowtail ends. Spaces
// are the band, the quadrant blocks are the tails.
var LogoRibbon = []string{
	`▜          ▛`,
	`▟          ▙`,
}

const (
	// logoBrandX offsets LogoBrand inside the ribbon.
	logoBrandX = 2
	// logoSmallX and logoSmallY offset LogoSmall from the ribbon's top-left.
	logoSmallX = 12
	logoSmallY = 1

	// LogoWidth is the header width the logo needs, including a right margin.
	LogoWidth = logoSmallX + 23 + 1
	// LogoHeight is the header height the logo needs.
	LogoHeight = logoSmallY + 6
)

var (
	ribbonBand = tcell.NewHexColor(0xffffff)
	ribbonTail = tcell.NewHexColor(0xbdbdbd)
	ribbonInk  = tcell.NewHexColor(0x000000)
)

// Logo draws the brand ribbon with the cls logo in front of it.
type Logo struct {
	*tview.Box
}

// NewLogo returns the header logo.
func NewLogo() *Logo {
	return &Logo{Box: tview.NewBox()}
}

// Draw paints the ribbon, then its text, then LogoSmall, so any cell LogoSmall
// shares with the ribbon shows cls.
func (l *Logo) Draw(screen tcell.Screen) {
	l.Box.DrawForSubclass(screen, l)
	x, y, w, h := l.GetInnerRect()
	bg := tcell.StyleDefault.Background(l.GetBackgroundColor())

	// put draws lines at (dx, dy); style picks each cell's style, or skips the
	// cell when it returns false.
	put := func(lines []string, dx, dy int, style func(rune) (tcell.Style, bool)) {
		for row, line := range lines {
			if dy+row >= h {
				return
			}
			col := 0
			for _, r := range line {
				if dx+col >= w {
					break
				}
				if st, ok := style(r); ok {
					screen.SetContent(x+dx+col, y+dy+row, r, nil, st)
				}
				col++
			}
		}
	}

	band := tcell.StyleDefault.Background(ribbonBand)
	tail := bg.Foreground(ribbonTail)
	put(LogoRibbon, 0, 0, func(r rune) (tcell.Style, bool) {
		if r == ' ' {
			return band, true
		}
		return tail, true
	})

	ink := band.Foreground(ribbonInk).Bold(true).Italic(true)
	put(LogoBrand, logoBrandX, 0, func(r rune) (tcell.Style, bool) {
		return ink, r != ' '
	})

	cls := bg.Foreground(tcell.ColorOrange)
	put(LogoSmall, logoSmallX, logoSmallY, func(r rune) (tcell.Style, bool) {
		return cls, r != ' '
	})
}
