package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

var (
	bytesPerLine = flag.Int("b", 16, "Bytes per line")
	offset       = flag.Int("o", 0, "Offset to start")
	length       = flag.Int("l", 0, "Bytes to show (0=all)")
	addr         = flag.Bool("a", true, "Show addresses")
	hexOnly      = flag.Bool("x", false, "Hex only (no ASCII)")
	canonical    = flag.Bool("c", false, "Canonical hex+ASCII")
)

func main() {
	flag.Parse()

	file := os.Stdin
	if flag.NArg() > 0 {
		f, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		file = f
	}

	data := make([]byte, *length)
	if *offset > 0 {
		file.Seek(int64(*offset), 0)
	}
	n, _ := io.ReadAll(file)
	data = n
	if *length > 0 && len(data) > *length {
		data = data[:*length]
	}

	for i := 0; i < len(data); i += *bytesPerLine {
		if *addr {
			fmt.Printf("%08x  ", i+*offset)
		}

		// Hex part
		for j := 0; j < *bytesPerLine; j++ {
			if i+j < len(data) {
				fmt.Printf("%02x ", data[i+j])
			} else {
				fmt.Print("   ")
			}
			if j == 7 {
				fmt.Print(" ")
			}
		}

		if !*hexOnly {
			fmt.Print(" |")
			// ASCII part
			for j := 0; j < *bytesPerLine && i+j < len(data); j++ {
				c := data[i+j]
				if c >= 32 && c < 127 {
					fmt.Printf("%c", c)
				} else {
					fmt.Print(".")
				}
			}
			fmt.Print("|")
		}

		fmt.Println()
	}
}
