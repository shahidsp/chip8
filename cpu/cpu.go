package cpu

import (
	"chip8/display"
	"context"
	"log"
	"os"
	"runtime/debug"
	"sync"
	"time"
)

var (
	CPU *cpu
)

func init() {
	/*if len(os.Args) < 2 {
		panic(fmt.Errorf("no ROM specified"))
	}

	if len(os.Args) > 3 {
		panic(fmt.Errorf("too many arguments"))
	}*/

	CPU = &cpu{
		v:            [16]byte{},
		i:            0,
		pc:           0,
		stackPointer: 0,
		stack:        [16]uint16{},
		delayTimer:   0,
		soundTimer:   0,
		memory:       [4096]byte{},
		stopFlag:     new(sync.WaitGroup),
		Debug:        true,
	}
	CPU.startTimer()
	CPU.pc = 0x200
	CPU.stackPointer = 0
}

type cpu struct {
	v            [16]byte
	i            uint16
	pc           uint16
	stackPointer uint8
	stack        [16]uint16
	delayTimer   uint8
	soundTimer   uint8
	memory       [4096]byte
	stopFlag     *sync.WaitGroup
	Debug        bool
}

func (c *cpu) SetDelayTimer(t uint8) {
	c.delayTimer = t
}

func (c *cpu) SetSoundTimer(t uint8) {
	c.soundTimer = t
}

func (c *cpu) startTimer() {
	ticker := time.NewTicker(time.Second / 60)
	go func() {
		for range ticker.C {
			if c.delayTimer > 0 {
				c.delayTimer--
			}
			if c.soundTimer > 0 {
				c.soundTimer--
				if err := display.Beep(); err != nil {
					panic(err)
				}
			}
		}
	}()
}

func (c *cpu) loadRom(filePath string) {
	rom, err := os.ReadFile(filePath)
	if err != nil {
		log.Println("error loading ROM")
		log.Fatal(err.Error())
	}

	copy(c.memory[0x200:], rom)
}

func (c *cpu) Start(rom string) {
	CPU.loadRom(rom)
	log.Println("ROM loaded successfully")
	displayContext, cancel := context.WithCancel(context.Background())
	display.InitDisplay(displayContext, cancel)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("cpu panic: %v", r)
				log.Fatalf("panic at %s", debug.Stack())
			}
		}()
		c.loop()
	}()
	select {
	case <-displayContext.Done():
		os.Exit(0)
	}
}

func (c *cpu) Stop() {

}

func (c *cpu) loop() {
	for {
		opcode := c.fetch()
		instruction := Decode(opcode)
		instruction()

	}
}

func (c *cpu) fetch() uint16 {
	opcode := (uint16(c.memory[c.pc]) << 8) | uint16(c.memory[c.pc+1])
	c.pc += 2
	return opcode
}

func (c *cpu) push(val uint16) {
	if c.stackPointer >= 16 {
		log.Fatal("stack overflow")
	}
	c.stack[c.stackPointer] = val
	c.stackPointer++
}

func (c *cpu) pop() uint16 {
	if c.stackPointer == 16 {
		log.Fatal("stack underflow")
	}
	c.stackPointer--
	return c.stack[c.stackPointer]
}
