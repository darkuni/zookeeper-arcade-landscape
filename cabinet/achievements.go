package cabinet

import (
	"image"

	"github.com/darkuni/zookeeper-arcade-landscape/internal/achieve"
	"github.com/darkuni/zookeeper-arcade-landscape/internal/video"
)

// Zoo Keeper has no RetroAchievements set: these are our own, in the same
// style (progression, score, and a few skill ones), built on the Zoo
// Keeper+ tracker and the game's RAM.
const achievementGame = "zookeeper"

var achievementList = []achieve.Def{
	{ID: 1, Title: "First Shift", Desc: "Complete round 1", Points: 3, Kind: "progression"},
	{ID: 2, Title: "Senior Keeper", Desc: "Complete round 3", Points: 5, Kind: "progression"},
	{ID: 3, Title: "Head Keeper", Desc: "Complete round 5", Points: 10, Kind: "progression"},
	{ID: 4, Title: "Zoo Director", Desc: "Complete round 8", Points: 25, Kind: "progression"},
	{ID: 5, Title: "Lifetime Appointment", Desc: "Complete round 12", Points: 50, Kind: "win"},
	{ID: 6, Title: "Locked Up Tight", Desc: "Complete a round with every animal still inside the zoo", Points: 10},
	{ID: 7, Title: "Back in Your Cage", Desc: "Net 10 animals back into the zoo in one game", Points: 5},
	{ID: 8, Title: "Animal Control", Desc: "Net 30 animals back into the zoo in one game", Points: 10},
	{ID: 9, Title: "Triple Threat", Desc: "Land a triple jump (2,000 points)", Points: 10},
	{ID: 10, Title: "Keeper of the Month", Desc: "Score 25,000 points", Points: 5},
	{ID: 11, Title: "Keeper of the Year", Desc: "Score 50,000 points", Points: 10},
	{ID: 12, Title: "Zoo Hall of Fame", Desc: "Score 100,000 points", Points: 25},
	{ID: 13, Title: "Don't Get Cocky", Desc: "Complete 5 rounds in a row without using the net", Points: 25},
}

// Data CPU RAM.
const (
	zkScore     = 0x49a // player 1 score: 3 BCD bytes, high first, in hundreds
	zkAnimalEnd = 0x4d3 // last animal slot (byte offset, 16 bit)
	zkAnimalSt  = 0x5a6 // + slot: 0 = still inside the zoo
)

type achRun struct {
	started bool
	rounds  int
	netAt   int // animals netted when the round began
	noNet   int // rounds in a row finished without the net
}

// stockDIPs: Zoo Keeper keeps its settings in battery RAM, not on DIP
// switches; there is nothing to check.
func (a *Cabinet) stockDIPs() (bool, string) { return true, "" }

func zbcd(v byte) int { return int(v>>4)*10 + int(v&15) }

func (a *Cabinet) checkAchievements() {
	if a.tr.Cur != 0 { // player 1's game only
		return
	}
	run := &a.run
	g := a.tr.GameP[0]
	rd := func(x uint16) byte { return a.b.Data.Bus.Read(x) }
	net := 0
	for _, n := range g.Net {
		net += n
	}
	if !run.started {
		*run = achRun{started: true, rounds: g.Rounds, netAt: net}
	}
	if g.Rounds > run.rounds {
		run.rounds = g.Rounds
		if net == run.netAt {
			if run.noNet++; run.noNet >= 5 {
				a.ach.Unlock(13)
			}
		} else {
			run.noNet = 0
		}
		run.netAt = net
		for _, c := range []struct{ n, id int }{{1, 1}, {3, 2}, {5, 3}, {8, 4}, {12, 5}} {
			if g.Rounds >= c.n {
				a.ach.Unlock(c.id)
			}
		}
		// every animal still in its pen as the round ends
		end := int(rd(zkAnimalEnd))<<8 | int(rd(zkAnimalEnd+1))
		out := 0
		for y := 0; y <= end && y < 64; y += 2 {
			if rd(uint16(zkAnimalSt+y)) != 0 {
				out++
			}
		}
		if out == 0 && end > 0 {
			a.ach.Unlock(6)
		}
	}
	if net >= 10 {
		a.ach.Unlock(7)
	}
	if net >= 30 {
		a.ach.Unlock(8)
	}
	if g.BestJump >= 2000 {
		a.ach.Unlock(9)
	}
	score := (zbcd(rd(zkScore))*10000 + zbcd(rd(zkScore+1))*100 + zbcd(rd(zkScore+2))) * 100
	switch {
	case score >= 100000:
		a.ach.Unlock(12)
		fallthrough
	case score >= 50000:
		a.ach.Unlock(11)
		fallthrough
	case score >= 25000:
		a.ach.Unlock(10)
	}
}

// Achievement is one of the game's achievements.
type Achievement = achieve.Def

// AchievementGame is the game's key in the shared progress file.
const AchievementGame = achievementGame

// Achievements is the game's achievement list, for front ends.
func Achievements() []Achievement { return append([]Achievement(nil), achievementList...) }

func (a *Cabinet) updateAchievements() {
	ok, why := a.stockDIPs()
	a.ach.SetEligible(ok, why)
	if a.tr.Active {
		a.checkAchievements()
	} else {
		a.run = achRun{}
	}
	a.ach.Frame()
}

// drawAchievements puts the unlock pop-up at the foot of the play field.
func (a *Cabinet) drawAchievements(img *image.RGBA) {
	if img.Bounds().Dx() == video.LandW {
		a.ach.DrawToast(img, (video.LandW-248)/2, 248)
		return
	}
	a.ach.DrawToast(img, 0, img.Bounds().Dx())
}
