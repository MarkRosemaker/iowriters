package bytesprogress_test

import (
	"fmt"
	"io"
	"strings"

	"github.com/MarkRosemaker/iowriters/bytesprogress"
)

func Example() {
	progress := bytesprogress.New(10, func(total int64) { fmt.Println(total, "bytes so far") })

	var copied strings.Builder

	// one letter at a time, as a slow source would give them
	for _, letter := range "The quick brown fox jumps" {
		if _, err := io.WriteString(io.MultiWriter(&copied, progress), string(letter)); err != nil {
			panic(err)
		}
	}

	fmt.Println(progress.Total(), "bytes in all:", copied.String())
	// Output:
	// 10 bytes so far
	// 20 bytes so far
	// 25 bytes in all: The quick brown fox jumps
}
