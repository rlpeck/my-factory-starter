package main

import "testing"

func TestGrowthAndScore(t *testing.T) {
	g := newGame()
	g.food = point{6, 9}
	g.step()
	if g.score != 1 || len(g.body) != 4 || g.body[0] != (point{6, 9}) || g.body[3] != (point{3, 9}) {
		t.Fatalf("bad growth: %+v", g)
	}
	for _, p := range g.body {
		if p == g.food {
			t.Fatal("food placed on snake")
		}
	}
}

func TestTurnRejectsReversal(t *testing.T) {
	g := newGame()
	g.turn(point{-1, 0})
	if g.next != (point{1, 0}) {
		t.Fatal("accepted reversal")
	}
	g.turn(point{0, -1})
	g.turn(point{-1, 0})
	g.step()
	if g.body[0] != (point{5, 8}) {
		t.Fatal("did not apply first legal turn")
	}
}

func TestCollisions(t *testing.T) {
	right := point{1, 0}
	for _, tc := range []struct {
		name string
		body []point
		dead bool
	}{
		{"wall", []point{{width - 1, 1}, {width - 2, 1}}, true},
		{"body", []point{{1, 1}, {1, 2}, {2, 2}, {2, 1}, {2, 0}}, true},
		{"vacating tail", []point{{1, 1}, {1, 2}, {2, 2}, {2, 1}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game{body: tc.body, direction: right, next: right, food: point{0, 0}}
			g.step()
			if g.dead != tc.dead {
				t.Fatalf("dead = %v, want %v", g.dead, tc.dead)
			}
		})
	}
}

func TestFullBoard(t *testing.T) {
	g := game{direction: point{1, 0}, next: point{1, 0}, food: point{1, 0}}
	for y := range height {
		for x := range width {
			if p := (point{x, y}); p != g.food {
				g.body = append(g.body, p)
			}
		}
	}
	g.step()
	if !g.won || len(g.body) != width*height {
		t.Fatal("last piece of food did not finish the board")
	}
	if got := len(g.frame()); got != minRows || got > 24 {
		t.Fatalf("victory frame has %d rows", got)
	}
}
