package main

import (
	"bufio"
	"fmt"
	"io"
	"math/rand"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const (
	width   = 16
	height  = 18
	minRows = height + 5
	minCols = width*2 + 3 // Borders plus a spare column to avoid wrapping.
)

type point struct{ x, y int }

type game struct {
	body            []point // Head first.
	direction, next point
	food            point
	score           int
	dead, won       bool
}

func newGame() *game {
	g := &game{
		body:      []point{{5, 9}, {4, 9}, {3, 9}},
		direction: point{1, 0},
		next:      point{1, 0},
	}
	g.placeFood()
	return g
}

func (g *game) placeFood() {
	free := make([]point, 0, width*height-len(g.body))
	occupied := make(map[point]bool, len(g.body))
	for _, p := range g.body {
		occupied[p] = true
	}
	for y := range height {
		for x := range width {
			p := point{x, y}
			if !occupied[p] {
				free = append(free, p)
			}
		}
	}
	if len(free) == 0 {
		g.won = true
		return
	}
	g.food = free[rand.Intn(len(free))]
}

func (g *game) turn(d point) {
	if g.next == g.direction && d != (point{-g.direction.x, -g.direction.y}) {
		g.next = d
	}
}

func (g *game) step() {
	if g.dead || g.won {
		return
	}
	g.direction = g.next
	h := point{g.body[0].x + g.direction.x, g.body[0].y + g.direction.y}
	if h.x < 0 || h.x >= width || h.y < 0 || h.y >= height {
		g.dead = true
		return
	}
	grow := h == g.food
	end := len(g.body)
	if !grow {
		end-- // The old tail vacates its cell on this tick.
	}
	for _, p := range g.body[:end] {
		if p == h {
			g.dead = true
			return
		}
	}
	if grow {
		g.body = append(g.body, point{})
	}
	copy(g.body[1:], g.body)
	g.body[0] = h
	if grow {
		g.score++
		g.placeFood()
	}
}

func (g *game) frame() []string {
	const (
		reset = "\x1b[0m"
		cyan  = "\x1b[36m"
	)
	var cells [height][width]string
	if !g.won {
		cells[g.food.y][g.food.x] = "\x1b[91m◆ " + reset
	}
	for i, p := range g.body {
		if i == 0 {
			cells[p.y][p.x] = "\x1b[92m● " + reset
		} else {
			cells[p.y][p.x] = "\x1b[32m■ " + reset
		}
	}
	rows := []string{
		fmt.Sprintf("\x1b[1;96m◈ SNAKE ◈%s   Score: %d", reset, g.score),
		cyan + "╭" + strings.Repeat("─", width*2) + "╮" + reset,
	}
	for _, row := range cells {
		var line strings.Builder
		line.WriteString(cyan + "│" + reset)
		for _, cell := range row {
			if cell == "" {
				cell = "  "
			}
			line.WriteString(cell)
		}
		line.WriteString(cyan + "│" + reset)
		rows = append(rows, line.String())
	}
	rows = append(rows, cyan+"╰"+strings.Repeat("─", width*2)+"╯"+reset,
		"Arrows / WASD · R restart · Q quit")
	switch {
	case g.dead:
		return append(rows, "\x1b[1;91m✕ Game over!  R to play again"+reset)
	case g.won:
		return append(rows, "\x1b[1;93m★ Board clear!  R to play again"+reset)
	default:
		return append(rows, "\x1b[91m◆"+reset+" Eat gems to grow")
	}
}

func draw(w io.Writer, rows []string) error {
	var frame strings.Builder
	for i, row := range rows {
		// Address rows directly: printing a newline at the bottom can scroll.
		fmt.Fprintf(&frame, "\x1b[%d;1H%s\x1b[K", i+1, row)
	}
	_, err := io.WriteString(w, frame.String())
	return err
}

func readKeys(r io.Reader, keys chan<- byte, done <-chan struct{}) {
	defer close(keys)
	input := bufio.NewReader(r)
	var escape int
	for {
		b, err := input.ReadByte()
		if err != nil {
			return
		}
		switch {
		case b == 27:
			escape = 1
			continue
		case escape == 1 && (b == '[' || b == 'O'):
			escape = 2
			continue
		case escape == 2:
			escape = 0
			switch b {
			case 'A':
				b = 'w'
			case 'B':
				b = 's'
			case 'C':
				b = 'd'
			case 'D':
				b = 'a'
			default:
				continue
			}
		}
		escape = 0
		select {
		case keys <- b:
		case <-done:
			return
		}
	}
}

func stty(tty *os.File, args ...string) (string, error) {
	cmd := exec.Command("stty", args...)
	cmd.Stdin = tty
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

func fits(tty *os.File) bool {
	size, err := stty(tty, "size")
	var rows, cols int
	if err != nil {
		return false
	}
	_, err = fmt.Sscan(size, &rows, &cols)
	return err == nil && rows >= minRows && cols >= minCols
}

func play(tty *os.File) error {
	saved, err := stty(tty, "-g")
	if err != nil {
		return fmt.Errorf("cannot read terminal settings: %w", err)
	}
	stop := make(chan os.Signal, 1)
	resize := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	signal.Notify(resize, syscall.SIGWINCH)
	defer signal.Stop(stop)
	defer signal.Stop(resize)
	defer stty(tty, saved)
	if _, err := stty(tty, "-icanon", "-echo", "-ixon", "min", "1", "time", "0"); err != nil {
		return fmt.Errorf("cannot configure terminal: %w", err)
	}
	defer io.WriteString(tty, "\x1b[0m\x1b[?25h\x1b[?1049l")
	if _, err := io.WriteString(tty, "\x1b[?1049h\x1b[?25l\x1b[2J"); err != nil {
		return err
	}
	keys := make(chan byte)
	done := make(chan struct{})
	defer close(done)
	go readKeys(tty, keys, done)

	const speed = 160 * time.Millisecond
	ticker := time.NewTicker(speed)
	defer ticker.Stop()
	g := newGame()
	ready := fits(tty)
	render := func() error {
		if !ready {
			return draw(tty, []string{"Resize or Q to quit"})
		}
		return draw(tty, g.frame())
	}
	for {
		if err := render(); err != nil {
			return err
		}
		select {
		case <-stop:
			return nil
		case <-resize:
			ready = fits(tty)
			ticker.Reset(speed)
			if _, err := io.WriteString(tty, "\x1b[2J"); err != nil {
				return err
			}
		case <-ticker.C:
			if ready {
				g.step()
			}
		case key, ok := <-keys:
			if !ok || key == 'q' || key == 'Q' {
				return nil
			}
			switch key {
			case 'w', 'W':
				g.turn(point{0, -1})
			case 'a', 'A':
				g.turn(point{-1, 0})
			case 's', 'S':
				g.turn(point{0, 1})
			case 'd', 'D':
				g.turn(point{1, 0})
			case 'r', 'R':
				g = newGame()
				ticker.Reset(speed)
			}
		}
	}
}

func main() {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err == nil {
		defer tty.Close()
		err = play(tty)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Snake:", err)
		os.Exit(1)
	}
}
