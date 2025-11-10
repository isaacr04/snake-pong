package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"time"

	"github.com/gdamore/tcell/v2"
)

// Point represents a position in the game
type Point struct {
	X, Y int
}

// Direction represents movement direction
type Direction int

const (
	Up Direction = iota
	Down
	Left
	Right
	None
)

// Paddle represents a player's paddle (snake-like)
type Paddle struct {
	Segments  []Point
	Direction Direction
	NextDir   Direction
	Score     int
	PlayerNum int
}

// Ball represents the game ball
type Ball struct {
	X, Y   float64
	VX, VY float64
}

// Game represents the game state
type Game struct {
	Width, Height int
	Paddle1       *Paddle
	Paddle2       *Paddle
	Ball          *Ball
	Screen        tcell.Screen
	Running       bool
	Paused        bool
}

// NewPaddle creates a new paddle
func NewPaddle(x, y int, playerNum int) *Paddle {
	segments := []Point{{X: x, Y: y}}
	// Add 2 more segments for initial length of 3
	for i := 1; i < 3; i++ {
		if playerNum == 1 {
			segments = append(segments, Point{X: x + i, Y: y})
		} else {
			segments = append(segments, Point{X: x - i, Y: y})
		}
	}
	return &Paddle{
		Segments:  segments,
		Direction: None,
		NextDir:   None,
		Score:     0,
		PlayerNum: playerNum,
	}
}

// Move moves the paddle in the current direction
func (p *Paddle) Move() {
	if p.Direction == None {
		return
	}

	head := p.Segments[0]
	var newHead Point

	switch p.Direction {
	case Up:
		newHead = Point{X: head.X, Y: head.Y - 1}
	case Down:
		newHead = Point{X: head.X, Y: head.Y + 1}
	case Left:
		newHead = Point{X: head.X - 1, Y: head.Y}
	case Right:
		newHead = Point{X: head.X + 1, Y: head.Y}
	}

	// Add new head
	p.Segments = append([]Point{newHead}, p.Segments...)

	// Remove tail (keeps same length)
	p.Segments = p.Segments[:len(p.Segments)-1]
}

// SetDirection sets the next direction for the paddle
func (p *Paddle) SetDirection(dir Direction) {
	// Prevent 180-degree turns
	if p.Direction == Up && dir == Down ||
		p.Direction == Down && dir == Up ||
		p.Direction == Left && dir == Right ||
		p.Direction == Right && dir == Left {
		return
	}
	p.NextDir = dir
}

// UpdateDirection updates the paddle's direction
func (p *Paddle) UpdateDirection() {
	if p.NextDir != None {
		p.Direction = p.NextDir
	}
}

// CheckSelfCollision checks if the paddle's head collides with its body
func (p *Paddle) CheckSelfCollision() bool {
	head := p.Segments[0]
	for i := 1; i < len(p.Segments); i++ {
		if head.X == p.Segments[i].X && head.Y == p.Segments[i].Y {
			return true
		}
	}
	return false
}

// Grow adds a segment to the paddle
func (p *Paddle) Grow() {
	tail := p.Segments[len(p.Segments)-1]
	p.Segments = append(p.Segments, tail)
}

// NewBall creates a new ball
func NewBall(x, y float64) *Ball {
	// Random initial velocity
	angle := rand.Float64() * 2 * math.Pi
	speed := 0.5
	vx := math.Cos(angle) * speed
	vy := math.Sin(angle) * speed

	// Ensure the ball moves somewhat horizontally
	if math.Abs(vx) < 0.2 {
		if vx > 0 {
			vx = 0.3
		} else {
			vx = -0.3
		}
	}

	return &Ball{
		X:  x,
		Y:  y,
		VX: vx,
		VY: vy,
	}
}

// Update updates the ball position
func (b *Ball) Update() {
	b.X += b.VX
	b.Y += b.VY
}

// NewGame creates a new game
func NewGame(screen tcell.Screen) *Game {
	width, height := screen.Size()

	// Create paddles on opposite sides
	paddle1 := NewPaddle(5, height/2, 1)
	paddle2 := NewPaddle(width-6, height/2, 2)

	// Create ball in the center
	ball := NewBall(float64(width/2), float64(height/2))

	return &Game{
		Width:   width,
		Height:  height,
		Paddle1: paddle1,
		Paddle2: paddle2,
		Ball:    ball,
		Screen:  screen,
		Running: true,
		Paused:  false,
	}
}

// HandleInput handles keyboard input
func (g *Game) HandleInput(ev *tcell.EventKey) {
	switch ev.Key() {
	case tcell.KeyEscape, tcell.KeyCtrlC:
		g.Running = false
	case tcell.KeyRune:
		switch ev.Rune() {
		// Player 1 (WASD)
		case 'w', 'W':
			g.Paddle1.SetDirection(Up)
		case 's', 'S':
			g.Paddle1.SetDirection(Down)
		case 'a', 'A':
			g.Paddle1.SetDirection(Left)
		case 'd', 'D':
			g.Paddle1.SetDirection(Right)
		// Pause
		case 'p', 'P', ' ':
			g.Paused = !g.Paused
		case 'q', 'Q':
			g.Running = false
		}
	case tcell.KeyUp:
		g.Paddle2.SetDirection(Up)
	case tcell.KeyDown:
		g.Paddle2.SetDirection(Down)
	case tcell.KeyLeft:
		g.Paddle2.SetDirection(Left)
	case tcell.KeyRight:
		g.Paddle2.SetDirection(Right)
	}
}

// CheckBallPaddleCollision checks if the ball collides with a paddle
func (g *Game) CheckBallPaddleCollision(paddle *Paddle) bool {
	ballX := int(math.Round(g.Ball.X))
	ballY := int(math.Round(g.Ball.Y))

	for _, segment := range paddle.Segments {
		if ballX == segment.X && ballY == segment.Y {
			return true
		}
	}
	return false
}

// ReflectBall reflects the ball off a paddle
func (g *Game) ReflectBall(paddle *Paddle) {
	// Find which segment was hit
	ballX := int(math.Round(g.Ball.X))
	ballY := int(math.Round(g.Ball.Y))

	for _, segment := range paddle.Segments {
		if ballX == segment.X && ballY == segment.Y {
			// Reflect based on which side was hit
			// Simple reflection - reverse horizontal velocity
			if paddle.PlayerNum == 1 {
				if g.Ball.VX < 0 {
					g.Ball.VX = -g.Ball.VX
				}
			} else {
				if g.Ball.VX > 0 {
					g.Ball.VX = -g.Ball.VX
				}
			}

			// Add some randomness to the vertical velocity
			g.Ball.VY += (rand.Float64() - 0.5) * 0.3

			// Increase speed slightly
			speedIncrease := 1.05
			g.Ball.VX *= speedIncrease
			g.Ball.VY *= speedIncrease

			// Cap maximum speed
			maxSpeed := 2.0
			speed := math.Sqrt(g.Ball.VX*g.Ball.VX + g.Ball.VY*g.Ball.VY)
			if speed > maxSpeed {
				g.Ball.VX = (g.Ball.VX / speed) * maxSpeed
				g.Ball.VY = (g.Ball.VY / speed) * maxSpeed
			}

			break
		}
	}
}

// ResetRound resets the game for a new round
func (g *Game) ResetRound() {
	// Reset ball to center
	g.Ball = NewBall(float64(g.Width/2), float64(g.Height/2))

	// Reset paddle positions but keep their length
	paddle1Length := len(g.Paddle1.Segments)
	g.Paddle1.Segments = []Point{{X: 5, Y: g.Height / 2}}
	for i := 1; i < paddle1Length; i++ {
		g.Paddle1.Segments = append(g.Paddle1.Segments, Point{X: 5 + i, Y: g.Height / 2})
	}

	paddle2Length := len(g.Paddle2.Segments)
	g.Paddle2.Segments = []Point{{X: g.Width - 6, Y: g.Height / 2}}
	for i := 1; i < paddle2Length; i++ {
		g.Paddle2.Segments = append(g.Paddle2.Segments, Point{X: g.Width - 6 - i, Y: g.Height / 2})
	}

	g.Paddle1.Direction = None
	g.Paddle1.NextDir = None
	g.Paddle2.Direction = None
	g.Paddle2.NextDir = None

	// Pause briefly to show score
	time.Sleep(1500 * time.Millisecond)
}

// Update updates the game state
func (g *Game) Update() {
	if g.Paused {
		return
	}

	// Update paddle directions
	g.Paddle1.UpdateDirection()
	g.Paddle2.UpdateDirection()

	// Move paddles
	g.Paddle1.Move()
	g.Paddle2.Move()

	// Check if paddles hit themselves
	if g.Paddle1.CheckSelfCollision() {
		g.Paddle2.Score++
		g.Paddle2.Grow()
		g.ResetRound()
		return
	}
	if g.Paddle2.CheckSelfCollision() {
		g.Paddle1.Score++
		g.Paddle1.Grow()
		g.ResetRound()
		return
	}

	// Keep paddles in bounds
	for i, segment := range g.Paddle1.Segments {
		if segment.X < 1 {
			g.Paddle1.Segments[i].X = 1
		}
		if segment.X >= g.Width-1 {
			g.Paddle1.Segments[i].X = g.Width - 2
		}
		if segment.Y < 1 {
			g.Paddle1.Segments[i].Y = 1
		}
		if segment.Y >= g.Height-1 {
			g.Paddle1.Segments[i].Y = g.Height - 2
		}
	}
	for i, segment := range g.Paddle2.Segments {
		if segment.X < 1 {
			g.Paddle2.Segments[i].X = 1
		}
		if segment.X >= g.Width-1 {
			g.Paddle2.Segments[i].X = g.Width - 2
		}
		if segment.Y < 1 {
			g.Paddle2.Segments[i].Y = 1
		}
		if segment.Y >= g.Height-1 {
			g.Paddle2.Segments[i].Y = g.Height - 2
		}
	}

	// Update ball
	g.Ball.Update()

	// Check ball collision with paddles
	if g.CheckBallPaddleCollision(g.Paddle1) {
		g.ReflectBall(g.Paddle1)
	}
	if g.CheckBallPaddleCollision(g.Paddle2) {
		g.ReflectBall(g.Paddle2)
	}

	// Check ball collision with top and bottom walls
	if g.Ball.Y <= 1 || g.Ball.Y >= float64(g.Height-2) {
		g.Ball.VY = -g.Ball.VY
	}

	// Check if ball went off left or right side (score)
	if g.Ball.X <= 0 {
		g.Paddle2.Score++
		g.Paddle2.Grow()
		g.ResetRound()
	} else if g.Ball.X >= float64(g.Width-1) {
		g.Paddle1.Score++
		g.Paddle1.Grow()
		g.ResetRound()
	}
}

// Render renders the game
func (g *Game) Render() {
	g.Screen.Clear()

	style := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
	paddleStyle1 := tcell.StyleDefault.Foreground(tcell.ColorGreen).Background(tcell.ColorBlack)
	paddleStyle2 := tcell.StyleDefault.Foreground(tcell.ColorBlue).Background(tcell.ColorBlack)
	ballStyle := tcell.StyleDefault.Foreground(tcell.ColorRed).Background(tcell.ColorBlack)

	// Draw borders
	for x := 0; x < g.Width; x++ {
		g.Screen.SetContent(x, 0, '═', nil, style)
		g.Screen.SetContent(x, g.Height-1, '═', nil, style)
	}
	for y := 0; y < g.Height; y++ {
		g.Screen.SetContent(0, y, '║', nil, style)
		g.Screen.SetContent(g.Width-1, y, '║', nil, style)
	}
	g.Screen.SetContent(0, 0, '╔', nil, style)
	g.Screen.SetContent(g.Width-1, 0, '╗', nil, style)
	g.Screen.SetContent(0, g.Height-1, '╚', nil, style)
	g.Screen.SetContent(g.Width-1, g.Height-1, '╝', nil, style)

	// Draw center line
	for y := 1; y < g.Height-1; y++ {
		if y%2 == 0 {
			g.Screen.SetContent(g.Width/2, y, '┆', nil, style)
		}
	}

	// Draw paddle 1 (green)
	for i, segment := range g.Paddle1.Segments {
		char := '█'
		if i == 0 {
			char = '◉' // Head
		}
		g.Screen.SetContent(segment.X, segment.Y, char, nil, paddleStyle1)
	}

	// Draw paddle 2 (blue)
	for i, segment := range g.Paddle2.Segments {
		char := '█'
		if i == 0 {
			char = '◉' // Head
		}
		g.Screen.SetContent(segment.X, segment.Y, char, nil, paddleStyle2)
	}

	// Draw ball
	ballX := int(math.Round(g.Ball.X))
	ballY := int(math.Round(g.Ball.Y))
	g.Screen.SetContent(ballX, ballY, '●', nil, ballStyle)

	// Draw scores
	scoreText := fmt.Sprintf("Player 1 (WASD): %d  |  Player 2 (Arrows): %d", g.Paddle1.Score, g.Paddle2.Score)
	for i, ch := range scoreText {
		x := (g.Width-len(scoreText))/2 + i
		if x > 0 && x < g.Width-1 {
			g.Screen.SetContent(x, 0, ch, nil, style)
		}
	}

	// Draw pause message if paused
	if g.Paused {
		pauseText := "PAUSED - Press SPACE to continue"
		y := g.Height / 2
		for i, ch := range pauseText {
			x := (g.Width-len(pauseText))/2 + i
			g.Screen.SetContent(x, y, ch, nil, tcell.StyleDefault.Foreground(tcell.ColorYellow).Background(tcell.ColorBlack))
		}
	}

	// Draw controls hint
	controlsText := "Q:Quit | SPACE:Pause"
	for i, ch := range controlsText {
		x := (g.Width-len(controlsText))/2 + i
		if x > 0 && x < g.Width-1 {
			g.Screen.SetContent(x, g.Height-1, ch, nil, style)
		}
	}

	g.Screen.Show()
}

// Run runs the game loop
func (g *Game) Run() {
	// Event channel for input
	eventChan := make(chan tcell.Event)
	go func() {
		for {
			eventChan <- g.Screen.PollEvent()
		}
	}()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for g.Running {
		select {
		case ev := <-eventChan:
			switch ev := ev.(type) {
			case *tcell.EventKey:
				g.HandleInput(ev)
			case *tcell.EventResize:
				g.Screen.Sync()
			}
		case <-ticker.C:
			g.Update()
			g.Render()
		}
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	// Initialize screen
	screen, err := tcell.NewScreen()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating screen: %v\n", err)
		os.Exit(1)
	}

	if err := screen.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing screen: %v\n", err)
		os.Exit(1)
	}

	screen.SetStyle(tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack))
	screen.Clear()

	// Create and run game
	game := NewGame(screen)

	// Show welcome screen
	screen.Clear()
	title := "SNONG - Snake + Pong"
	instructions := []string{
		"",
		"Two players control snake-like paddles to bounce a ball.",
		"If you hit yourself, you lose the round!",
		"Each point you score makes your paddle grow longer.",
		"",
		"Player 1 (Green): WASD keys",
		"Player 2 (Blue): Arrow keys",
		"",
		"Press SPACE to pause, Q to quit",
		"",
		"Press any key to start...",
	}

	width, height := screen.Size()
	y := height/2 - len(instructions)/2 - 2

	for i, ch := range title {
		x := (width-len(title))/2 + i
		screen.SetContent(x, y, ch, nil, tcell.StyleDefault.Foreground(tcell.ColorYellow).Background(tcell.ColorBlack))
	}
	y += 2

	for _, line := range instructions {
		for i, ch := range line {
			x := (width-len(line))/2 + i
			screen.SetContent(x, y, ch, nil, tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack))
		}
		y++
	}

	screen.Show()

	// Wait for key press
	for {
		ev := screen.PollEvent()
		if _, ok := ev.(*tcell.EventKey); ok {
			break
		}
	}

	// Run the game
	game.Run()

	// Cleanup
	screen.Fini()

	// Show final scores
	fmt.Println("\n=== SNONG - Final Scores ===")
	fmt.Printf("Player 1 (Green): %d\n", game.Paddle1.Score)
	fmt.Printf("Player 2 (Blue): %d\n", game.Paddle2.Score)
	if game.Paddle1.Score > game.Paddle2.Score {
		fmt.Println("Player 1 WINS!")
	} else if game.Paddle2.Score > game.Paddle1.Score {
		fmt.Println("Player 2 WINS!")
	} else {
		fmt.Println("It's a TIE!")
	}
	fmt.Println("\nThanks for playing!")
}
