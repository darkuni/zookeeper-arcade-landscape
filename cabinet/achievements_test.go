package cabinet

import (
	"os"
	"strings"
	"testing"

	"github.com/darkuni/zookeeper-arcade-landscape/internal/achieve"
	"github.com/darkuni/zookeeper-arcade-landscape/internal/assets"
	"github.com/darkuni/zookeeper-arcade-landscape/internal/board"
	"github.com/darkuni/zookeeper-arcade-landscape/internal/stats"
)

// TestAchievementsPlay runs a scripted game and lists what unlocks, and
// when. ROM: $ROM_ZIP.
func TestAchievementsPlay(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	r, err := assets.Load(strings.Split(zip, ",")...)
	if err != nil {
		t.Fatal(err)
	}
	b := board.New(r)
	b.NVRAM = board.FactoryNVRAM(r)
	b.Reset()
	a := &Cabinet{b: b, tr: stats.New()}
	b.Hook = func(pc uint16) { a.tr.OnPC(b, pc) }
	a.ach = achieve.New(achievementGame, achievementList, nil)
	dirs := []byte{board.JoyLeft, board.JoyUp, board.JoyRight, board.JoyDown}
	var target float64
	for f := 0; f < 6000; f++ {
		joy, cp := byte(0xff), byte(0xff)
		if f >= 600 && f < 604 {
			cp &^= board.Coin1
		}
		if f >= 1600 && f < 1615 {
			joy &^= board.JoyStart1
		}
		if f > 1800 {
			joy &^= dirs[(f/50+f/23)%4]
			if f%40 < 3 {
				joy &^= board.JoyButton
			}
		}
		b.Joy1, b.Joy2, b.CoinPort = joy, joy, cp
		target += 1e9 / 60
		b.RunTo(target)
		b.DrainSamples()
		a.tr.Frame(b, joy, true, b.Frame[:])
		before := map[int]bool{}
		for _, d := range achievementList {
			before[d.ID] = a.ach.Has(d.ID)
		}
		a.updateAchievements()
		for _, d := range achievementList {
			if a.ach.Has(d.ID) && !before[d.ID] {
				t.Logf("frame %5d round %d: %s", f, a.tr.Round, d.Title)
			}
		}
	}
	rd := func(x uint16) byte { return b.Data.Bus.Read(x) }
	t.Logf("score bytes %02x %02x %02x, game %+v", rd(zkScore), rd(zkScore+1), rd(zkScore+2), a.tr.GameP[0])
	n, total, p, all := a.ach.Count()
	t.Logf("%d / %d achievements, %d / %d points", n, total, p, all)
}
