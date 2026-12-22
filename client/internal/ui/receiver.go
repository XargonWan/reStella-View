package ui

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
)

// offeredRow is one programme the BS-X was handed when the town started.
type offeredRow struct {
	building, title, until string
	atHome                 bool
}

// drawReceiver says what the BS-X can receive from this session: the programmes on air when it was started, and until
// when each is on. It is NOT the contents of the Memory Pack: the Snes9x core gives a front end its battery RAM (the
// player's name and data) but not the pack or the PSRAM, so what is stored there cannot be listed from outside.
// Returns the height used.
func (g *Game) drawReceiver(dst *ebiten.Image, x, y, w float64, maxRows int) float64 {
	g.mu.Lock()
	rows, at, key := g.offered, g.offeredAt, g.offeredKey
	g.mu.Unlock()
	changed := !at.IsZero() && key != broadcastKey(g.snapshot())
	rowH := 22.0
	n := len(rows)
	if n > maxRows {
		n = maxRows
	}
	h := 62.0 + float64(n)*rowH
	if len(rows) == 0 {
		h = 62
	}
	fillRect(dst, x, y, w, h, colPanel2)
	strokeRect(dst, x, y, w, h, colLine)
	drawText(dst, "BS-X RECEIVER", x+10, y+8, 14, colGold, true)
	if len(rows) == 0 {
		message := "Start BS-X to see what it is offered."
		if !at.IsZero() {
			message = "No native programmes exported at " + at.Format("15:04") + ". Reset to refresh."
		}
		drawText(dst, wrapOne(message, w-20, 13), x+10, y+34, 13, colMuted, false)
		return h + 6
	}
	message := fmt.Sprintf("Offered at %s. New programmes arrive live: walk out to town and back home.", at.Format("15:04"))
	if changed {
		message = "Broadcast changing... if it does not update, save and Reset."
	}
	drawText(dst, wrapOne(message, w-20, 12), x+10, y+30, 12, colMuted, false)
	yy := y + 52
	for i := 0; i < n; i++ {
		r := rows[i]
		if l := wrap(r.building+": "+r.title, 13, w-96, false, 1); len(l) > 0 {
			drawText(dst, l[0], x+10, yy, 13, colFG, false)
		}
		drawText(dst, "to "+r.until, x+w-72, yy, 13, colMuted, false)
		yy += rowH
	}
	if len(rows) > n {
		drawText(dst, fmt.Sprintf("+%d more", len(rows)-n), x+10, yy, 12, colMuted, false)
	}
	return h + 6
}
