package main

import (
	"chip8/cpu"
	"github.com/gdamore/tcell/v2"
	"log"
	"os"
	"path/filepath"
	"sort"
)

func main() {
	if err := os.Remove("logs.log"); err != nil && !os.IsNotExist(err) {
		log.Fatal(err)
	}
	file, err := os.OpenFile("logs.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("error opening log file: %v", err)
	}
	log.SetOutput(file)
	defer func() {
		if r := recover(); r != nil {
			log.Fatalf("runtime panic: %v", r)
		}
	}()

	home, err := os.UserHomeDir()
	if err != nil {
		log.Println("error getting user home dir")
		log.Fatal(err)
	}
	cpu.CPU.Start(selectROM(filepath.Join(home, ".ch8")))
}

func selectROM(startDir string) string {
	startDir, _ = filepath.Abs(os.ExpandEnv(startDir))
	currentDir := startDir
	selectedIndex := 0

	s, err := tcell.NewScreen()
	if err != nil {
		log.Fatalf("screen init: %v", err)
	}
	if err = s.Init(); err != nil {
		log.Fatalf("screen start: %v", err)
	}
	defer s.Fini()

	style := tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorWhite)

	var entries []os.FileInfo

	draw := func() {
		s.Clear()
		width, _ := s.Size()

		for i, entry := range entries {
			name := entry.Name()
			if entry.IsDir() {
				name = name + "/"
			}
			styleToUse := style
			if i == selectedIndex {
				styleToUse = style.Reverse(true)
			}
			for j, r := range name {
				if j >= width {
					break
				}
				s.SetContent(j, i, r, nil, styleToUse)
			}
		}
		s.Show()
	}

	readDir := func(dir string) {
		files, err := os.ReadDir(dir)
		if err != nil {
			log.Fatalf("Failed to read dir: %v", err)
		}
		// Convert to FileInfo
		entries = nil
		for _, f := range files {
			info, _ := f.Info()
			entries = append(entries, info)
		}
		// Sort: directories first, then files
		sort.Slice(entries, func(i, j int) bool {
			if entries[i].IsDir() == entries[j].IsDir() {
				return entries[i].Name() < entries[j].Name()
			}
			return entries[i].IsDir()
		})
		selectedIndex = 0
	}

	readDir(currentDir)
	draw()

	for {
		ev := s.PollEvent()
		switch ev := ev.(type) {
		case *tcell.EventKey:
			switch ev.Key() {
			case tcell.KeyUp:
				if selectedIndex > 0 {
					selectedIndex--
				}
			case tcell.KeyDown:
				if selectedIndex < len(entries)-1 {
					selectedIndex++
				}
			case tcell.KeyEnter:
				selected := entries[selectedIndex]
				selectedPath := filepath.Join(currentDir, selected.Name())
				if selected.IsDir() {
					currentDir = selectedPath
					readDir(currentDir)
				} else {
					s.Fini()
					return selectedPath
				}
			case tcell.KeyBackspace, tcell.KeyBackspace2:
				parent := filepath.Dir(currentDir)
				if parent != currentDir {
					currentDir = parent
					readDir(currentDir)
				}
			case tcell.KeyEscape:
				s.Fini()
				os.Exit(0)
			}
			draw()
		case *tcell.EventResize:
			draw()
		}
	}
}
