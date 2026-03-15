package emulator

import (
	"fmt"
	"math/rand/v2"
)

const (
	cls    opcode = iota // 00E0 - Clear display
	ret                  // 00EE - Return from subroutine
	jp                   // 1nnn - Jump to address nnn
	call                 // 2nnn - Call subroutine at nnn
	sevx                 // 3xnn - Skip next instruction if Vx == nn
	snevx                // 4xnn - Skip next instruction if Vx != nn
	sevv                 // 5xy0 - Skip next instruction if Vx == Vy
	ldvx                 // 6xnn - Set Vx = nn
	addvx                // 7xnn - Set Vx = Vx + nn
	ldvv                 // 8xy0 - Set Vx = Vy
	or                   // 8xy1 - Set Vx = Vx OR Vy
	and                  // 8xy2 - Set Vx = Vx AND Vy
	xor                  // 8xy3 - Set Vx = Vx XOR Vy
	addvv                // 8xy4 - Set Vx = Vx + Vy, set VF = carry
	sub                  // 8xy5 - Set Vx = Vx - Vy, set VF = NOT borrow
	shr                  // 8xy6 - Set Vx = Vx SHR 1
	subn                 // 8xy7 - Set Vx = Vy - Vx, set VF = NOT borrow
	shl                  // 8xyE - Set Vx = Vx SHL 1
	snevv                // 9xy0 - Skip next instruction if Vx != Vy
	ldi                  // Annn - Set I = nnn
	jpv0                 // Bnnn - Jump to address nnn + V0
	rnd                  // Cxnn - Set Vx = random byte AND nn
	drw                  // Dxyn - Draw n-byte sprite at (Vx, Vy)
	skp                  // Ex9E - Skip next instruction if key in Vx is pressed
	sknp                 // ExA1 - Skip next instruction if key in Vx is not pressed
	ldvxdt               // Fx07 - Set Vx = delay timer
	ldvxk                // Fx0A - Wait for key press, store key in Vx
	lddtvx               // Fx15 - Set delay timer = Vx
	ldstvx               // Fx18 - Set sound timer = Vx
	addivx               // Fx1E - Set I = I + Vx
	ldfvx                // Fx29 - Set I = sprite address for digit in Vx
	ldbvx                // Fx33 - Store BCD of Vx at [I], [I+1], [I+2]
	ldivx                // Fx55 - Store V0..Vx in memory starting at I
	ldvxi                // Fx65 - Load V0..Vx from memory starting at I
)

type instruction struct {
	op  opcode
	x   byte
	y   byte
	n   byte
	nn  byte
	nnn uint16
}

func (in instruction) do(c *CPU) {

	imp, check := implementations[in.op]
	if !check {
		panic(fmt.Errorf("invalid (or unimplemented) opcode %04x", in.op))
	}

	imp(c, in)
}

// func (in *instruction) undo() {
// }

var implementations = map[opcode]func(c *CPU, in instruction){
	cls: func(c *CPU, in instruction) {
		for _, row := range c.Display {
			for i := range row {
				row[i] = false
			}
		}
	},
	jp: func(c *CPU, in instruction) {
		c.pc = int(in.nnn)
	},
	ldvx: func(c *CPU, in instruction) {
		c.vRegisters[in.x] = in.nn
	},
	addvx: func(c *CPU, in instruction) {
		c.vRegisters[in.x] += in.nn
	},
	ldi: func(c *CPU, in instruction) {
		c.i = in.nnn
	},
	drw: func(c *CPU, in instruction) {
		startX, y := c.vRegisters[in.x]%64, c.vRegisters[in.y]%32
		c.vRegisters[0xF] = 0

		for row := range in.n {
			spriteByte := c.memory[c.i+uint16(row)]
			x := startX

			for shift := range 8 {
				spriteBitSet := (spriteByte>>(7-shift))&1 == 1
				coordinateSet := c.Display[x][y]

				if spriteBitSet && coordinateSet {
					c.Display[x][y] = false
					c.vRegisters[0xF] = 1
				}

				if spriteBitSet && !coordinateSet {
					c.Display[x][y] = true
				}

				if x >= 64 {
					break
				}

				x++
			}
			y++
			if y >= 32 {
				break
			}
		}

	},
	ret: func(c *CPU, in instruction) {
		pc := c.stack[len(c.stack)-1]
		// pop
		c.stack = c.stack[:len(c.stack)-1]
		// set pc to popped address
		c.pc = int(pc)
	},
	call: func(c *CPU, in instruction) {
		addr := in.nnn
		c.stack = append(c.stack, uint16(c.pc))
		c.pc = int(addr)
	},
	sevx: func(c *CPU, in instruction) {
		vx := c.vRegisters[in.x]
		if vx == in.nn {
			c.pc += 2
		}
	},
	snevx: func(c *CPU, in instruction) {
		vx := c.vRegisters[in.x]
		if vx != in.nn {
			c.pc += 2
		}
	},
	sevv: func(c *CPU, in instruction) {
		vx := c.vRegisters[in.x]
		vy := c.vRegisters[in.y]
		if vx == vy {
			c.pc += 2
		}
	},
	snevv: func(c *CPU, in instruction) {
		vx := c.vRegisters[in.x]
		vy := c.vRegisters[in.y]
		if vx != vy {
			c.pc += 2
		}
	},
	ldvv: func(c *CPU, in instruction) {
		vy := c.vRegisters[in.y]
		c.vRegisters[in.x] = vy
	},
	or: func(c *CPU, in instruction) {
		vx := c.vRegisters[in.x]
		vy := c.vRegisters[in.y]
		c.vRegisters[in.x] = vx | vy
	},
	and: func(c *CPU, in instruction) {
		vx := c.vRegisters[in.x]
		vy := c.vRegisters[in.y]
		c.vRegisters[in.x] = vx & vy
	},
	xor: func(c *CPU, in instruction) {
		vx := c.vRegisters[in.x]
		vy := c.vRegisters[in.y]
		c.vRegisters[in.x] = vx ^ vy
	},
	addvv: func(c *CPU, in instruction) {
		vx := c.vRegisters[in.x]
		vy := c.vRegisters[in.y]
		c.vRegisters[in.x] = vx + vy

		if c.vRegisters[in.x] < vx {
			c.vRegisters[0xF] = 1
		} else {
			c.vRegisters[0xF] = 0
		}
	},
	sub: func(c *CPU, in instruction) {
		vx := c.vRegisters[in.x]
		vy := c.vRegisters[in.y]
		c.vRegisters[in.x] = vx - vy

		if vx >= vy {
			c.vRegisters[0xF] = 1
		} else {
			c.vRegisters[0xF] = 0
		}
	},
	subn: func(c *CPU, in instruction) {
		vx := c.vRegisters[in.x]
		vy := c.vRegisters[in.y]
		c.vRegisters[in.x] = vy - vx

		if vy >= vx {
			c.vRegisters[0xF] = 1
		} else {
			c.vRegisters[0xF] = 0
		}
	},
	shr: func(c *CPU, in instruction) {
		if c.copyOnShift {
			c.vRegisters[in.x] = c.vRegisters[in.y]
		}
		bit := c.vRegisters[in.x] & 1
		c.vRegisters[in.x] = c.vRegisters[in.x] >> 1
		c.vRegisters[0xF] = bit
	},
	shl: func(c *CPU, in instruction) {
		if c.copyOnShift {
			c.vRegisters[in.x] = c.vRegisters[in.y]
		}
		bit := (c.vRegisters[in.x] & 128) >> 7
		c.vRegisters[in.x] = c.vRegisters[in.x] << 1
		c.vRegisters[0xF] = bit
	},
	jpv0: func(c *CPU, in instruction) {
		c.pc = int(in.nnn) + int(c.vRegisters[0x0])
	},
	rnd: func(c *CPU, in instruction) {
		randomByte := byte(rand.IntN(256))
		c.vRegisters[in.x] = randomByte & in.nn
	},
	skp: func(c *CPU, in instruction) {
		keyIndex := c.vRegisters[in.x]
		keyPressed := c.keypad[keyIndex]
		if keyPressed {
			c.pc += 2
		}
	},
	sknp: func(c *CPU, in instruction) {
		keyIndex := c.vRegisters[in.x]
		keyPressed := c.keypad[keyIndex]
		if !keyPressed {
			c.pc += 2
		}
	},
	ldvxdt: func(c *CPU, in instruction) {
		c.vRegisters[in.x] = c.delayTimer
	},
	lddtvx: func(c *CPU, in instruction) {
		c.delayTimer = c.vRegisters[in.x]
	},
	ldstvx: func(c *CPU, in instruction) {
		c.soundTimer = c.vRegisters[in.x]
	},
	addivx: func(c *CPU, in instruction) {
		c.i += uint16(c.vRegisters[in.x])

		// set vf on overflow
		if c.i < uint16(c.vRegisters[in.x]) {
			c.vRegisters[0xF] = 1
		}
	},
	ldvxk: func(c *CPU, in instruction) {
		for key, pressed := range c.keypad {
			if pressed {
				c.vRegisters[in.x] = byte(key)
				return
			}
		}
		c.pc -= 2
	},
	ldfvx: func(c *CPU, in instruction) {
		c.i = 0x50 + uint16(c.vRegisters[in.x])*5
	},
	ldbvx: func(c *CPU, in instruction) {
		vx := c.vRegisters[in.x]

		c.memory[c.i] = vx / 100
		c.memory[c.i+1] = (vx / 10) % 10
		c.memory[c.i+2] = vx % 10

	},
	ldivx: func(c *CPU, in instruction) {
		// range from v0 to vx (inclusive)
		for index := range in.x + 1 {
			register := c.vRegisters[index]
			c.memory[c.i+uint16(index)] = register
		}
	},
	ldvxi: func(c *CPU, in instruction) {
		// range from v0 to vx (inclusive)
		for index := range in.x + 1 {
			value := c.memory[c.i+uint16(index)]
			c.vRegisters[index] = value
		}
	},
}
