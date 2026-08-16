package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Bz-Lxt/circbuf"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: circbuf item [item...]")
		os.Exit(1)
	}
	b, err := circbuf.New(8)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, arg := range os.Args[1:] {
		b.Push(arg)
	}
	fmt.Println(strings.Join(b.Snapshot(), " "))
}
