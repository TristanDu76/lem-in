package visualizer

import (
	"fmt"
	"image/color"
	"lemIn/models"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Game struct {
	rooms     []*models.Room
	links     []models.Link
	moves     [][]string
	startRoom *models.Room
	endRoom   *models.Room
	totalAnts int

	currentTurn  int
	isPlaying    bool
	speed        int
	frameCounter int

	antPositions map[int]string
	antProgress  map[int]float32 // Animation progress for smooth movement

	offsetX    float32
	offsetY    float32
	scale      float32
	minX, maxX int
	minY, maxY int

	// Animation & effects
	pulseTimer    float32
	particleTimer float32
	particles     []Particle
}

type Particle struct {
	x, y    float32
	vx, vy  float32
	life    float32
	maxLife float32
	size    float32
	col     color.RGBA
}

func NewGame(rooms []*models.Room, links []models.Link, moves [][]string,
	totalAnts int, startRoom, endRoom *models.Room) *Game {

	g := &Game{
		rooms:        rooms,
		links:        links,
		moves:        moves,
		startRoom:    startRoom,
		endRoom:      endRoom,
		totalAnts:    totalAnts,
		currentTurn:  0,
		isPlaying:    false,
		speed:        30,
		antPositions: make(map[int]string),
		antProgress:  make(map[int]float32),
		offsetX:      300,
		offsetY:      100,
		particles:    make([]Particle, 0),
	}

	g.calculateBounds()
	g.calculateScale()

	return g
}

func (g *Game) calculateBounds() {
	if len(g.rooms) == 0 {
		return
	}

	g.minX, g.maxX = g.rooms[0].X, g.rooms[0].X
	g.minY, g.maxY = g.rooms[0].Y, g.rooms[0].Y

	for _, room := range g.rooms {
		if room.X < g.minX {
			g.minX = room.X
		}
		if room.X > g.maxX {
			g.maxX = room.X
		}
		if room.Y < g.minY {
			g.minY = room.Y
		}
		if room.Y > g.maxY {
			g.maxY = room.Y
		}
	}
}

func (g *Game) calculateScale() {
	screenWidth := 700.0
	screenHeight := 600.0

	rangeX := float64(g.maxX - g.minX + 1)
	rangeY := float64(g.maxY - g.minY + 1)

	scaleX := screenWidth / rangeX
	scaleY := screenHeight / rangeY

	g.scale = float32(math.Min(scaleX, scaleY)) * 1.2
}

func (g *Game) getRoomPosition(room *models.Room) (float32, float32) {
	x := float32(room.X-g.minX)*g.scale + g.offsetX
	y := float32(room.Y-g.minY)*g.scale + g.offsetY
	return x, y
}

func (g *Game) Update() error {
	// Update timers
	g.pulseTimer += 0.05
	g.particleTimer += 0.1

	// Update particles
	for i := len(g.particles) - 1; i >= 0; i-- {
		p := &g.particles[i]
		p.x += p.vx
		p.y += p.vy
		p.life -= 0.02
		if p.life <= 0 {
			g.particles = append(g.particles[:i], g.particles[i+1:]...)
		}
	}

	// Space bar to play/pause
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.isPlaying = !g.isPlaying
	}

	// R to reset
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.currentTurn = 0
		g.antPositions = make(map[int]string)
		g.antProgress = make(map[int]float32)
		g.isPlaying = false
	}

	// Arrow keys to adjust speed
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
		if g.speed > 5 {
			g.speed -= 5
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) {
		if g.speed < 120 {
			g.speed += 5
		}
	}

	// Manual step forward/backward
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) || inpututil.IsKeyJustPressed(ebiten.KeyD) {
		g.stepForward()
		g.isPlaying = false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) || inpututil.IsKeyJustPressed(ebiten.KeyA) {
		g.stepBackward()
		g.isPlaying = false
	}

	// Auto-play
	if g.isPlaying {
		g.frameCounter++
		if g.frameCounter >= g.speed {
			g.frameCounter = 0
			g.stepForward()
		}
	}

	return nil
}

func (g *Game) stepForward() {
	if g.currentTurn >= len(g.moves) {
		g.isPlaying = false
		return
	}

	for _, move := range g.moves[g.currentTurn] {
		var antId int
		var roomName string
		fmt.Sscanf(move, "L%d-%s", &antId, &roomName)

		// Create particles when ant reaches end
		if g.endRoom != nil && roomName == g.endRoom.Name {
			room := g.getRoomByName(roomName)
			if room != nil {
				x, y := g.getRoomPosition(room)
				g.createSuccessParticles(x, y)
			}
		}

		g.antPositions[antId] = roomName
		g.antProgress[antId] = 0
	}

	g.currentTurn++
}

func (g *Game) stepBackward() {
	if g.currentTurn <= 0 {
		return
	}

	g.currentTurn--

	// Rebuild positions from scratch
	g.antPositions = make(map[int]string)
	g.antProgress = make(map[int]float32)
	for i := 0; i < g.currentTurn; i++ {
		for _, move := range g.moves[i] {
			var antId int
			var roomName string
			fmt.Sscanf(move, "L%d-%s", &antId, &roomName)
			g.antPositions[antId] = roomName
		}
	}
}

func (g *Game) getRoomByName(name string) *models.Room {
	for _, r := range g.rooms {
		if r.Name == name {
			return r
		}
	}
	return nil
}

func (g *Game) createSuccessParticles(x, y float32) {
	for i := 0; i < 12; i++ {
		angle := float64(i) * 2.0 * math.Pi / 12.0
		speed := float32(2.0 + math.Sin(float64(i))*1.0)
		g.particles = append(g.particles, Particle{
			x:       x,
			y:       y,
			vx:      float32(math.Cos(angle)) * speed,
			vy:      float32(math.Sin(angle)) * speed,
			life:    1.0,
			maxLife: 1.0,
			size:    4,
			col:     color.RGBA{255, 220, 100, 255},
		})
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Gradient background
	for y := 0; y < 800; y++ {
		ratio := float32(y) / 800.0
		r := uint8(10 + ratio*20)
		gb := uint8(15 + ratio*25)
		vector.DrawFilledRect(screen, 0, float32(y), 1200, 1, color.RGBA{r, gb, gb + 5, 255}, false)
	}

	// Draw particles
	for _, p := range g.particles {
		alpha := uint8(p.life / p.maxLife * 255)
		col := color.RGBA{p.col.R, p.col.G, p.col.B, alpha}
		vector.DrawFilledCircle(screen, p.x, p.y, p.size, col, false)
	}

	// Draw links with glow
	for _, link := range g.links {
		x1, y1 := g.getRoomPosition(link.Room1)
		x2, y2 := g.getRoomPosition(link.Room2)

		// Outer glow
		vector.StrokeLine(screen, x1, y1, x2, y2, 4, color.RGBA{50, 100, 150, 40}, false)
		// Main line
		vector.StrokeLine(screen, x1, y1, x2, y2, 2, color.RGBA{80, 150, 220, 180}, false)
	}

	// Draw rooms with glow effects
	pulse := float32(math.Sin(float64(g.pulseTimer)))

	for _, room := range g.rooms {
		x, y := g.getRoomPosition(room)

		var col color.RGBA
		var glowCol color.RGBA
		radius := float32(18)
		glowSize := radius + 4 + pulse*0.8

		if room.IsStart {
			col = color.RGBA{50, 255, 150, 255}
			glowCol = color.RGBA{50, 255, 150, 60}
			radius = 24
			glowSize = radius + 6 + pulse*1
		} else if room.IsEnd {
			col = color.RGBA{255, 100, 150, 255}
			glowCol = color.RGBA{255, 100, 150, 60}
			radius = 24
			glowSize = radius + 6 + pulse*1
		} else {
			col = color.RGBA{100, 180, 255, 255}
			glowCol = color.RGBA{100, 180, 255, 40}
		}

		// Outer glow (multiple layers)
		vector.DrawFilledCircle(screen, x, y, glowSize, glowCol, false)
		vector.DrawFilledCircle(screen, x, y, glowSize*0.7, glowCol, false)

		// Main room circle with gradient effect
		vector.DrawFilledCircle(screen, x, y, radius, col, false)

		// Inner highlight
		highlightCol := color.RGBA{255, 255, 255, 100}
		vector.DrawFilledCircle(screen, x-radius*0.3, y-radius*0.3, radius*0.4, highlightCol, false)

		// Border
		borderCol := color.RGBA{255, 255, 255, 200}
		vector.StrokeCircle(screen, x, y, radius, 2.5, borderCol, false)

		// Room name with shadow
		nameY := int(y) + int(radius) + 8
		ebitenutil.DebugPrintAt(screen, room.Name, int(x)-len(room.Name)*3+1, nameY+1)
		ebitenutil.DebugPrintAt(screen, room.Name, int(x)-len(room.Name)*3, nameY)
	}

	// Draw ants with enhanced visuals
	antColors := []color.RGBA{
		{255, 120, 120, 255},
		{120, 255, 120, 255},
		{120, 180, 255, 255},
		{255, 255, 120, 255},
		{255, 120, 255, 255},
		{120, 255, 255, 255},
		{255, 180, 100, 255},
		{180, 120, 255, 255},
	}

	antsPerRoom := make(map[string][]int)
	for antId, roomName := range g.antPositions {
		antsPerRoom[roomName] = append(antsPerRoom[roomName], antId)
	}

	// Sort ant IDs
	for _, antIds := range antsPerRoom {
		for i := 0; i < len(antIds)-1; i++ {
			for j := i + 1; j < len(antIds); j++ {
				if antIds[i] > antIds[j] {
					antIds[i], antIds[j] = antIds[j], antIds[i]
				}
			}
		}
	}

	for roomName, antIds := range antsPerRoom {
		room := g.getRoomByName(roomName)
		if room == nil {
			continue
		}

		x, y := g.getRoomPosition(room)
		numAnts := len(antIds)

		for i, antId := range antIds {
			angle := float64(i) * 2.0 * math.Pi / float64(numAnts)
			offsetDist := float32(40 + math.Sin(float64(g.pulseTimer)+float64(i))*1)
			antX := x + float32(math.Cos(angle))*offsetDist
			antY := y + float32(math.Sin(angle))*offsetDist

			antColor := antColors[(antId-1)%len(antColors)]

			// Ant glow
			glowColor := color.RGBA{antColor.R, antColor.G, antColor.B, 80}
			vector.DrawFilledCircle(screen, antX, antY, 12, glowColor, false)

			// Ant body
			vector.DrawFilledCircle(screen, antX, antY, 10, antColor, false)

			// Border
			vector.StrokeCircle(screen, antX, antY, 10, 3, color.RGBA{255, 255, 255, 255}, false)

			// Ant ID with better contrast
			idText := fmt.Sprintf("%d", antId)
			textWidth := len(idText) * 6
			textX := int(antX) - textWidth/2
			textY := int(antY) - 4
			// Main text
			ebitenutil.DebugPrintAt(screen, idText, textX, textY-3)
		}
	}

	// Draw modern UI
	g.drawModernUI(screen)
}

func (g *Game) drawModernUI(screen *ebiten.Image) {
	// Left panel background with transparency
	panelCol := color.RGBA{15, 20, 35, 220}
	vector.DrawFilledRect(screen, 10, 10, 280, 380, panelCol, false)
	vector.StrokeRect(screen, 10, 10, 280, 380, 2, color.RGBA{80, 150, 220, 150}, false)

	// Title with glow
	titleY := 25
	ebitenutil.DebugPrintAt(screen, "═══════════════════", 20, titleY-5)
	ebitenutil.DebugPrintAt(screen, "🐜 LEM-IN VISUALIZER", 25, titleY+10)
	ebitenutil.DebugPrintAt(screen, "═══════════════════", 20, titleY+25)

	// Stats
	y := 70
	antsFinished := 0
	if g.endRoom != nil {
		for _, roomName := range g.antPositions {
			if roomName == g.endRoom.Name {
				antsFinished++
			}
		}
	}

	// Progress bar
	progress := float32(antsFinished) / float32(g.totalAnts)
	barWidth := float32(250)
	barX := float32(25)
	barY := float32(y)

	// Progress bar background
	vector.DrawFilledRect(screen, barX, barY, barWidth, 20, color.RGBA{30, 40, 60, 255}, false)
	// Progress fill with gradient effect
	fillWidth := barWidth * progress
	vector.DrawFilledRect(screen, barX, barY, fillWidth, 20, color.RGBA{100, 255, 150, 255}, false)
	// Border
	vector.StrokeRect(screen, barX, barY, barWidth, 20, 2, color.RGBA{150, 200, 255, 255}, false)

	progressText := fmt.Sprintf("%.0f%%", progress*100)
	ebitenutil.DebugPrintAt(screen, progressText, int(barX+barWidth/2-15), int(barY+5))

	y += 35
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("⏱  Turn: %d / %d", g.currentTurn, len(g.moves)), 25, y)
	y += 25
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("🐜 Total Ants: %d", g.totalAnts), 25, y)
	y += 25
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("✓  Finished: %d", antsFinished), 25, y)
	y += 25
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("🏃 Active: %d", len(g.antPositions)-antsFinished), 25, y)
	y += 25
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("🏠 Rooms: %d", len(g.rooms)), 25, y)
	y += 25
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("🔗 Links: %d", len(g.links)), 25, y)
	y += 25

	speedStr := "⏸  PAUSED"
	if g.isPlaying {
		speedStr = fmt.Sprintf("▶  %.1fx Speed", 60.0/float64(g.speed))
	}
	ebitenutil.DebugPrintAt(screen, speedStr, 25, y)

	// Controls panel
	controlY := 720
	vector.DrawFilledRect(screen, 10, float32(controlY-10), 280, 70, panelCol, false)
	vector.StrokeRect(screen, 10, float32(controlY-10), 280, 70, 2, color.RGBA{80, 150, 220, 150}, false)

	ebitenutil.DebugPrintAt(screen, "⌨  CONTROLS", 25, controlY)
	controlY += 20
	ebitenutil.DebugPrintAt(screen, "SPACE: Play/Pause  R: Reset", 25, controlY)
	controlY += 15
	ebitenutil.DebugPrintAt(screen, "←→ or A/D: Step  ↑↓: Speed", 25, controlY)

	// Legend (bottom right)
	legendX := 950
	legendY := 720
	vector.DrawFilledRect(screen, float32(legendX-10), float32(legendY-10), 240, 70, panelCol, false)
	vector.StrokeRect(screen, float32(legendX-10), float32(legendY-10), 240, 70, 2, color.RGBA{80, 150, 220, 150}, false)

	ebitenutil.DebugPrintAt(screen, "LEGEND", legendX, legendY)
	legendY += 20
	vector.DrawFilledCircle(screen, float32(legendX+10), float32(legendY+5), 8, color.RGBA{50, 255, 150, 255}, false)
	ebitenutil.DebugPrintAt(screen, "Start Room", legendX+25, legendY)
	legendY += 15
	vector.DrawFilledCircle(screen, float32(legendX+10), float32(legendY+5), 8, color.RGBA{255, 100, 150, 255}, false)
	ebitenutil.DebugPrintAt(screen, "End Room", legendX+25, legendY)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 1200, 800
}

func StartVisualization(rooms []*models.Room, links []models.Link, moves [][]string,
	totalAnts int, startRoom, endRoom *models.Room) {

	ebiten.SetWindowSize(1200, 800)
	ebiten.SetWindowTitle("🐜 Lem-in Visualizer - Modern Edition")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	game := NewGame(rooms, links, moves, totalAnts, startRoom, endRoom)

	if err := ebiten.RunGame(game); err != nil {
		panic(err)
	}
}
