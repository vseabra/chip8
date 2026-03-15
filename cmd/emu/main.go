package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	chip8 "github.com/vseabra/chip8/internal/emulator"
	window "github.com/vseabra/chip8/internal/window"
)

func readROM(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := f.Close(); err != nil {
			panic(err)
		}
	}()

	stat, err := f.Stat()
	if err != nil {
		return nil, err
	}

	buf := make([]byte, stat.Size())
	_, err = io.ReadFull(f, buf)
	if err != nil {
		return nil, err
	}

	return buf, nil
}

func repl(cpu *chip8.CPU, errs chan error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("----------------")

	for {
		fmt.Printf("-> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF {
				errs <- err
				return
			}
		}
		text := strings.ReplaceAll(input, "\n", "")

		switch text {
			case "help":
				fmt.Println("available commands: step, help, state, next, prev")
			case "step":
				fmt.Println("unimplemented")
			case "state":
				fmt.Printf("current state: %+v\n", cpu)
			default:
				fmt.Printf("unknown command: %s\n", text)
		}
}
}

func main() {
	args := os.Args
	if len(args) != 2 {
		fmt.Println("usage: chip8 <path_to_rom>")
		os.Exit(1)
	}

	rom, err := readROM(args[1])
	if err != nil {
		panic(err)
	}

	emu := chip8.NewCPU()
	err = emu.LoadROM(rom)
	if err != nil {
		panic(err)
	}

	replErrs := make(chan error)
	go window.Init("Chip8 Emulator")
	go repl(emu, replErrs)

	for {
		select {
		case <-window.ShouldQuitChan:
			fmt.Println("Exiting... \nreason: window closed.")
			os.Exit(0)
		case err := <-replErrs:
			fmt.Printf("Exiting... \nreason: %v\n", err)
			os.Exit(1)
		default:
			time.Sleep(16 * time.Millisecond)
			err := emu.Step()

			// TODO: check if we actually need to update the frame buffer!
			var frame = emu.Display
			window.Framebuffer.Store(&frame)
			window.Refresh()
			emu.PollInput(window.ProduceInput())

			if err != nil {
				panic(err)
			}
		}

	}
}
