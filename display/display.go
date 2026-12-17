package display

import (
	"context"
	"github.com/gdamore/tcell/v2"
	"log"
	"sync"
	"time"
)

var (
	displayX    = 0x40
	displayY    = 0x20
	pixelStates = struct {
		states [64][32]bool
		mutex  sync.Mutex
	}{
		states: [64][32]bool{},
		mutex:  sync.Mutex{},
	}
	keyStates = struct {
		states [16]bool
		mutex  sync.Mutex
	}{
		states: [16]bool{},
		mutex:  sync.Mutex{},
	}
	KeyBuffer []byte
	s         tcell.Screen
	style     = tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorWhite)
	ctx       context.Context
	stop      context.CancelFunc
	pause     bool
	fxoa      = make(chan tcell.Event)
)

func InitDisplay(c context.Context, cancel context.CancelFunc) {
	log.Println("Initializing display")
	ctx, stop = c, cancel
	pause = false
	var err error
	s, err = tcell.NewScreen()
	if err != nil {
		log.Fatalf("Failed to initialize tcell screen: %v", err)
	}
	if err = s.Init(); err != nil {
		log.Fatalf("Failed to initialize screen: %v", err)
	}
	log.Println("Setting screen style")
	s.SetStyle(style)
	/*x, y := s.Size()
	if x < displayX {
		x = displayX
	}
	if y < displayY {
		y = displayY
	}*/
	log.Println("Setting size")

	x, y := s.Size()
	if x < displayX || y < displayY {
		s.SetSize(displayX, displayY)
	}

	s.Show()
	log.Println("Starting display...")
	start()
	log.Println("Done starting display")
}

func Clear() {
	s.Clear()
	clearAllPixels()
	Draw()
}

func GetPixel(x int, y int) bool {
	pixelStates.mutex.Lock()
	defer pixelStates.mutex.Unlock()
	return pixelStates.states[x][y]
}

func TogglePixel(x int, y int) {
	pixelStates.mutex.Lock()
	defer pixelStates.mutex.Unlock()
	pixelStates.states[x][y] = !pixelStates.states[x][y]
}

func clearAllPixels() {
	pixelStates.mutex.Lock()
	defer pixelStates.mutex.Unlock()
	for i := range pixelStates.states {
		for j := range pixelStates.states[i] {
			pixelStates.states[i][j] = false
		}
	}
}

func Draw() {
	pixelStates.mutex.Lock()
	defer pixelStates.mutex.Unlock()
	// Calculate top-left coordinates to center the display
	width, height := s.Size()
	startX := (width - displayX) / 2
	startY := (height - displayY) / 2
	for x, col := range pixelStates.states {
		for y, bit := range col {
			var pixel rune
			if bit {
				pixel = tcell.RuneBlock
			} else {
				pixel = ' '
			}
			s.SetContent(startX+x, startY+y, pixel, nil, style)
		}
	}
	s.Show()
}

func start() {
	go loop()
}

func keyStatesCleaner(key int) {
	time.Sleep(300 * time.Millisecond)
	setKeyState(key, false)
}

func loop() {
	for {
		e := s.PollEvent()
		if pause {
			fxoa <- e
			continue
		}
		switch ev := e.(type) {
		case *tcell.EventKey:
			key, _ := checkKey(ev)
			if key == ' ' {
				continue
			}
			setKeyState(key, true)
			go keyStatesCleaner(key)
		}
	}
}

func resize() {
	s.Clear()
	Draw()
}

func FX0A() byte {
	log.Println("FX0A")
	k := 0
	b := false
	for {
		pause = true
		e := <-fxoa
		pause = false
		switch ev := e.(type) {
		case *tcell.EventKey:
			k, b = checkKey(ev)
		case *tcell.EventResize:
			resize()
		}
		if b {
			break
		}
	}
	return byte(k)
}

func checkKey(ev *tcell.EventKey) (keyIndex int, ok bool) {
	log.Println("checking key")
	if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyCtrlC {
		s.Fini()
		stop()
		return ' ', true
	}
	if ev.Key() != tcell.KeyRune {
		return ' ', false
	}
	key := ev.Rune()
	switch key {
	case '1':
		return 0x1, true
	case '2':
		return 0x2, true
	case '3':
		return 0x3, true
	case '4':
		return 0xc, true
	case 'q':
		return 0x4, true
	case 'w':
		return 0x5, true
	case 'e':
		return 0x6, true
	case 'r':
		return 0xd, true
	case 'a':
		return 0x7, true
	case 's':
		return 0x8, true
	case 'd':
		return 0x9, true
	case 'f':
		return 0xe, true
	case 'z':
		return 0xa, true
	case 'x':
		return 0x0, true
	case 'c':
		return 0xb, true
	case 'v':
		return 0xf, true
	}
	return ' ', false
}

func GetKeyState(index int) bool {
	keyStates.mutex.Lock()
	defer keyStates.mutex.Unlock()
	return keyStates.states[index]
}

func setKeyState(index int, state bool) {
	keyStates.mutex.Lock()
	defer keyStates.mutex.Unlock()
	keyStates.states[index] = state
}

func Beep() error {
	return s.Beep()
}
