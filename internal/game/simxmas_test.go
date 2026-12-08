package game

import (
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"
)

// TestSimXmas measures how many Christmas ornaments one hero of class SIM_CLASS gathers in SIM_HOURS (48 when
// unset) of Christmas, to check the Christmas shop's prices.
func TestSimXmas(t *testing.T) {
	cs := os.Getenv("SIM_CLASS")
	if cs == "" || !XmasOn {
		t.Skip()
	}
	ci, _ := strconv.Atoi(cs)
	hours := 48
	if h, err := strconv.Atoi(os.Getenv("SIM_HOURS")); err == nil {
		hours = h
	}
	rec := newSimRecorder()
	for _, seed := range simSeeds {
		r := NewRunner(Class(ci), ProfileCareful, seed)
		g := r.Game
		g.Guild.Clock = time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC).UnixMilli()
		s := rec.series(Class(ci), "Natal", seed)
		const sample = 15 * 60000
		for ms := int64(0); ms < int64(hours)*3600000; ms += sample {
			r.Advance(sample)
			rec.add(s, r.Ms, g)
			s.Points[len(s.Points)-1].Ornaments = ornaments(g)
		}
		rec.done(s)
		fmt.Printf("RESULT %s seed %d: %d ornaments in %dh, floor %d, deaths %d\n", Class(ci).Name(), seed, ornaments(g), hours, g.MaxDepth, g.Deaths)
	}
}
