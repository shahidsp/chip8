package cpu

import (
	"fmt"
	"log"
)

func aluDecode(opcode uint16) func() {
	switch opcode & 0xF000 {
	case 0x6000: //Vx = immediate value
		return func() {
			x := (opcode & 0x0F00) >> 8
			NN := byte(opcode & 0x00FF)
			CPU.v[x] = NN
		}
	case 0x7000: //Vx = Vx + NN no carry
		return func() {
			x := (opcode & 0x0F00) >> 8
			NN := byte(opcode & 0x00FF)
			CPU.v[x] += NN
		}
	case 0x8000: //bitwise operations
		return bitwiseOps(opcode)
	}
	return func() {
		errMsg := fmt.Sprintf("illegal opcode %04X", opcode)
		if CPU.Debug {
			log.Print(errMsg)
		} else {
			log.Fatal(errMsg)
		}
	}
}

func bitwiseOps(opcode uint16) func() {
	switch opcode & 0x000F {
	case 0x0000: //Vx = Vy
		return func() {
			x := (opcode & 0x0F00) >> 8
			y := (opcode & 0x00F0) >> 4
			CPU.v[x] = CPU.v[y]
		}
	case 0x0001: //Vx = Vx OR Vy
		return func() {
			x := (opcode & 0x0F00) >> 8
			y := (opcode & 0x00F0) >> 4
			CPU.v[x] = CPU.v[x] | CPU.v[y]
			CPU.v[0xF] = 0
		}
	case 0x0002: //Vx = Vx AND Vy
		return func() {
			x := (opcode & 0x0F00) >> 8
			y := (opcode & 0x00F0) >> 4
			CPU.v[x] = CPU.v[x] & CPU.v[y]
			CPU.v[0xF] = 0
		}
	case 0x0003: //Vx = Vx XOR Vy
		return func() {
			x := (opcode & 0x0F00) >> 8
			y := (opcode & 0x00F0) >> 4
			CPU.v[x] = CPU.v[x] ^ CPU.v[y]
			CPU.v[0xF] = 0
		}
	case 0x0004: //add w/ carry
		return func() {
			x := (opcode & 0x0F00) >> 8
			y := (opcode & 0x00F0) >> 4
			sum := uint(CPU.v[x]) + uint(CPU.v[y])
			CPU.v[x] = byte(sum)
			//log.Printf("opcode: %#x", opcode)
			//log.Printf("operation: %d+%d=%d", CPU.v[x], CPU.v[y], sum)

			if sum > 0xFF {
				CPU.v[0xF] = 1
				//log.Println("carry")
			} else {
				CPU.v[0xF] = 0
			}
		}
	case 0x0005: //Vx - Vy
		return func() {
			x := (opcode & 0x0F00) >> 8
			y := (opcode & 0x00F0) >> 4
			//log.Printf("opcode: %#x", opcode)
			flag := false
			if CPU.v[x] >= CPU.v[y] {
				flag = true
			}
			res := CPU.v[x] - CPU.v[y]
			//log.Printf("operation: %d-%d=%d", CPU.v[x], CPU.v[y], res)
			//log.Printf("flag: %t", flag)
			CPU.v[x] = res
			if flag {
				CPU.v[0xF] = 1
			} else {
				CPU.v[0xF] = 0
			}

		}
	case 0x0006: //shift Vx right
		return func() {
			/*log.Printf("opcode: %#x", opcode)
			log.Printf("registers: %X", CPU.v)*/

			x := (opcode & 0x0F00) >> 8
			y := (opcode & 0x00F0) >> 4
			/*log.Printf("x, y: %#x, %#x", x, y)
			log.Printf("register x and y: %#x, %#x", CPU.v[x], CPU.v[y])*/

			CPU.v[x] = CPU.v[y]
			//log.Printf("reg x after swap: %#x", CPU.v[x])

			flag := CPU.v[x] & 0x1
			res := CPU.v[x] >> 1
			/*log.Printf("flag: %#x", flag)
			log.Printf("result: %#x", res)*/

			CPU.v[x] = res
			CPU.v[0xF] = flag

			/*log.Printf("V[x]: %#x", CPU.v[x])
			log.Printf("V[0xF]: %#x", CPU.v[0xF])*/

		}
	case 0x0007: //Vy - Vx
		return func() {
			x := (opcode & 0x0F00) >> 8
			y := (opcode & 0x00F0) >> 4

			flag := false
			if CPU.v[x] <= CPU.v[y] {
				flag = true
			}
			CPU.v[x] = CPU.v[y] - CPU.v[x]
			if flag {
				CPU.v[0xF] = 1
			} else {
				CPU.v[0xF] = 0
			}
		}
	case 0x000E: //shift Vx left
		return func() {
			/*x := (opcode & 0x0F00) >> 8
			CPU.v[0xF] = (CPU.v[x] & 0x80) >> 7
			CPU.v[x] = CPU.v[x] << 1*/

			x := (opcode & 0x0F00) >> 8
			y := (opcode & 0x00F0) >> 4
			CPU.v[x] = CPU.v[y]
			flag := CPU.v[x] >> 7
			res := CPU.v[x] << 1
			CPU.v[x] = res
			CPU.v[0xF] = flag
		}
	}
	return func() {
		errMsg := fmt.Sprintf("illegal opcode %04X", opcode)
		if CPU.Debug {
			log.Print(errMsg)
		} else {
			log.Fatal(errMsg)
		}
	}
}
