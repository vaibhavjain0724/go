package main

import (
	"fmt"
	"io"
	"os"
)

func Countdown(out io.Writer) {
	for k := 3; k > 0; k-- {
		fmt.Fprintln(out, k)
	}
}

func main() {
	Countdown(os.Stdout)
}
