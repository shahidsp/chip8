package cpu

import (
	"chip8/display"
	"fmt"
	"log"
	"math/rand/v2"
)

func Decode(opcode uint16) func() {
	switch opcode & 0xF000 {
	case 0x0000:
		switch opcode & 0xFF {
		case 0x00E0: //clear screen
			return func() {
				display.Clear()
			}
		case 0x00EE: //return
			return func() {
				CPU.pc = CPU.pop()
			}
		}
	case 0x1000: //jump to immediate
		return func() {
			CPU.pc = opcode & 0x0FFF
		}
	case 0x2000: //call
		return func() {
			CPU.push(CPU.pc)
			CPU.pc = opcode & 0x0FFF
		}
	case 0x3000: //jump if Vx == immediate
		return func() {
			x := (opcode & 0x0F00) >> 8
			nn := byte(opcode & 0x00FF)
			if CPU.v[x] == nn {
				CPU.pc += 2
			}
		}
	case 0x4000: //jump if Vx != immediate
		return func() {
			x := (opcode & 0x0F00) >> 8
			nn := byte(opcode & 0x00FF)
			if CPU.v[x] != nn {
				CPU.pc += 2
			}
		}
	case 0x5000: //jump if Vx == Vy
		return func() {
			x := (opcode & 0x0F00) >> 8
			y := (opcode & 0x00F0) >> 4
			if CPU.v[x] == CPU.v[y] {
				CPU.pc += 2
			}
		}
	case 0x6000, 0x7000, 0x8000: //alu
		return aluDecode(opcode)
	case 0x9000: //jump if Vx != Vy
		return func() {
			x := (opcode & 0x0F00) >> 8
			y := (opcode & 0x00F0) >> 4
			if CPU.v[x] != CPU.v[y] {
				CPU.pc += 2
			}
		}
	case 0xA000: //set index register
		return func() {
			CPU.i = opcode & 0x0FFF
		}
	case 0xB000: //jump to V0 + immediate
		return func() {
			nnn := opcode & 0x0FFF
			CPU.pc = uint16(CPU.v[0]) + nnn
		}
	case 0xC000: //generate random
		return func() {
			nn := opcode & 0xFF
			x := (opcode & 0x0F00) >> 8
			r := byte(rand.Uint() & 0xFF)
			CPU.v[x] = byte(nn) & r
		}
	case 0xD000: //display DXYN
		return func() {
			x := int(CPU.v[(opcode&0x0F00)>>8]) % 64
			y := int(CPU.v[(opcode&0x00F0)>>4]) % 32
			n := int(opcode & 0xF)
			CPU.v[0xF] = 0

			for row := 0; row < n; row++ {
				spriteRow := CPU.memory[CPU.i+uint16(row)]
				for bitPosition := 0; bitPosition < 8; bitPosition++ {
					toggle := spriteRow&(0x80>>bitPosition) != 0
					xFinal := x + bitPosition
					yFinal := y + row
					if toggle && xFinal < 64 && yFinal < 32 {
						if display.GetPixel(xFinal, yFinal) {
							CPU.v[0xF] = 1
						}
						display.TogglePixel(xFinal, yFinal)
					}
				}
			}

			//time.Sleep(16600 * time.Microsecond)
			display.Draw()
		}
	case 0xE000: //skip if key
		switch opcode & 0xFF {
		case 0x9E: //skip if key pressed
			return func() {
				x := (opcode & 0x0F00) >> 8
				if display.GetKeyState(int(CPU.v[x])) {
					CPU.pc += 2
				}
			}
		case 0xA1: //skip if not pressed
			return func() {
				x := (opcode & 0x0F00) >> 8
				if !display.GetKeyState(int(CPU.v[x])) {
					CPU.pc += 2
				}
			}
		}
	case 0xF000:
		switch opcode & 0xFF {
		case 0x07: //get delay timer
			return func() {
				x := (opcode & 0x0F00) >> 8
				CPU.v[x] = CPU.delayTimer
			}

		case 0x0A: //wait for and store keypress in Vx
			return func() {
				x := (opcode & 0x0F00) >> 8
				CPU.v[x] = display.FX0A()
			}
		case 0x15: //set delay timer
			return func() {
				x := (opcode & 0x0F00) >> 8
				CPU.SetDelayTimer(CPU.v[x])
			}
		case 0x18: //set sound timer
			return func() {
				x := (opcode & 0x0F00) >> 8
				CPU.SetSoundTimer(CPU.v[x])
			}
		case 0x1E: //Add Vx to I
			return func() {
				x := (opcode & 0x0F00) >> 8
				CPU.i += uint16(CPU.v[x])
			}
		case 0x29: //Set I = location of sprite for digit vx (font)
			return func() {
				x := (opcode & 0x0F00) >> 8
				CPU.i = uint16(CPU.v[x] * 5)
			}
		case 0x33: //Store BCD representation of Vx at I, I+1, and I+2
			return func() {
				x := (opcode & 0x0F00) >> 8
				val := CPU.v[x]
				CPU.memory[CPU.i+0] = val / 100
				CPU.memory[CPU.i+1] = (val / 10) % 10
				CPU.memory[CPU.i+2] = val % 10
			}
		case 0x55: //Store V0 through Vx in memory starting at I
			return func() {
				x := (opcode & 0x0F00) >> 8
				for i := uint16(0); i < x+1; i++ {
					CPU.memory[CPU.i+i] = CPU.v[i]
				}
				CPU.i += x + 1
			}
		case 0x65: //load V0 through Vx from memory starting at I
			return func() {
				x := (opcode & 0x0F00) >> 8
				for i := uint16(0); i < x+1; i++ {
					CPU.v[i] = CPU.memory[CPU.i+i]
				}
				CPU.i += x + 1
			}
		}
	}

	errorString := fmt.Sprintf("invalid opcode: 0x%04x\n", opcode)
	if CPU.Debug {
		return func() {
			log.Println(errorString)
		}
	} else {
		return func() {
			log.Fatal(errorString)
		}
	}
}
