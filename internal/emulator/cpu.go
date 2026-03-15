package emulator

import (
	"fmt"
)

type opcode uint16

type CPU struct {
	memory      [4096]byte
	Display     [64][32]bool
	pc          int
	i           uint16
	stack       []uint16
	delayTimer  byte
	soundTimer  byte
	vRegisters  [16]byte
	keypad      [16]bool
	copyOnShift bool
}

var font = [...]byte{
	0xF0, 0x90, 0x90, 0x90, 0xF0, // 0
	0x20, 0x60, 0x20, 0x20, 0x70, // 1
	0xF0, 0x10, 0xF0, 0x80, 0xF0, // 2
	0xF0, 0x10, 0xF0, 0x10, 0xF0, // 3
	0x90, 0x90, 0xF0, 0x10, 0x10, // 4
	0xF0, 0x80, 0xF0, 0x10, 0xF0, // 5
	0xF0, 0x80, 0xF0, 0x90, 0xF0, // 6
	0xF0, 0x10, 0x20, 0x40, 0x40, // 7
	0xF0, 0x90, 0xF0, 0x90, 0xF0, // 8
	0xF0, 0x90, 0xF0, 0x10, 0xF0, // 9
	0xF0, 0x90, 0xF0, 0x90, 0x90, // A
	0xE0, 0x90, 0xE0, 0x90, 0xE0, // B
	0xF0, 0x80, 0x80, 0x80, 0xF0, // C
	0xE0, 0x90, 0x90, 0x90, 0xE0, // D
	0xF0, 0x80, 0xF0, 0x80, 0xF0, // E
	0xF0, 0x80, 0xF0, 0x80, 0x80, // F
}

func NewCPU() *CPU {
	c := CPU{pc: 0x200}

	const fontStart = 0x50

	for i, fontByte := range font {
		c.memory[fontStart+i] = fontByte
	}

	return &c
}

func (c *CPU) LoadROM(buf []byte) error {
	copy(c.memory[0x200:], buf)
	return nil
}

func (c *CPU) PrintState() {
	fmt.Printf("pc: %d\n", c.pc)
}

func (c *CPU) Step() error {
	opcode, err := c.fetch()
	if err != nil {
		c.PrintState()
		return fmt.Errorf("fetch error at pc: %d : %w", c.pc, err)
	}

	ins, err := c.decode(opcode)
	if err != nil {
		c.PrintState()
		return fmt.Errorf("decode error at pc: %d : %w", c.pc, err)
	}

	c.pc += 2
	if c.delayTimer > 0 {
		c.delayTimer -= 1
	}
	if c.soundTimer > 0 {
		c.soundTimer -= 1
	}
	ins.do(c)

	return nil
}

func (c *CPU) PollInput(state [16]bool) {
	c.keypad = state
}

func (c *CPU) fetch() (opcode, error) {
	if c.pc+1 >= len(c.memory) {
		return 0, fmt.Errorf("fetch attempted to read out of bounds")
	}

	first := c.memory[c.pc]
	second := c.memory[c.pc+1]

	instruction := uint16(first)<<8 | uint16(second)

	return opcode(instruction), nil
}

func (c *CPU) decode(op opcode) (instruction, error) {
	first := op >> 12
	in := instruction{
		x:   byte((op & 0x0F00) >> 8),
		y:   byte((op & 0x00F0) >> 4),
		n:   byte(op & 0x000F),
		nn:  byte(op & 0x00FF),
		nnn: uint16(op & 0x0FFF),
	}

	switch first {
	case 0x0:
		if op == 0x00E0 {
			in.op = cls
		}
		if op == 0x00EE {
			in.op = ret
		}
	case 0x1:
		in.op = jp
	case 0x2:
		in.op = call
	case 0x3:
		in.op = sevx
	case 0x4:
		in.op = snevx
	case 0x5:
		in.op = sevv
	case 0x6:
		in.op = ldvx
	case 0x7:
		in.op = addvx
	case 0x8:
		switch in.n {
		case 0x0:
			in.op = ldvv
		case 0x1:
			in.op = or
		case 0x2:
			in.op = and
		case 0x3:
			in.op = xor
		case 0x4:
			in.op = addvv
		case 0x5:
			in.op = sub
		case 0x6:
			in.op = shr
		case 0x7:
			in.op = subn
		case 0xE:
			in.op = shl
		default:
			return instruction{}, fmt.Errorf("unimplemented opcode %04X", op)
		}
	case 0x9:
		in.op = snevv
	case 0xA:
		in.op = ldi
	case 0xB:
		in.op = jpv0
	case 0xC:
		in.op = rnd
	case 0xD:
		in.op = drw
	case 0xE:
		switch in.nn {
		case 0x9E:
			in.op = skp
		case 0xA1:
			in.op = sknp
		default:
			return instruction{}, fmt.Errorf("unimplemented opcode %04X", op)
		}
	case 0xF:
		switch in.nn {
		case 0x07:
			in.op = ldvxdt
		case 0x0A:
			in.op = ldvxk
		case 0x15:
			in.op = lddtvx
		case 0x18:
			in.op = ldstvx
		case 0x1E:
			in.op = addivx
		case 0x29:
			in.op = ldfvx
		case 0x33:
			in.op = ldbvx
		case 0x55:
			in.op = ldivx
		case 0x65:
			in.op = ldvxi
		default:
			return instruction{}, fmt.Errorf("unimplemented opcode %04X", op)
		}
	default:
		return instruction{}, fmt.Errorf("unimplemented opcode %04X", op)
	}
	return in, nil
}

func (c *CPU) String() string {
	return fmt.Sprintf(`CPU {
	pc: %d
	i: %d
	stack: %v
	delayTimer: %d
	soundTimer: %d
	vRegisters: %v
}`, c.pc, c.i, c.stack, c.delayTimer, c.soundTimer, c.vRegisters)

}
