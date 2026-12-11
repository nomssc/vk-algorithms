package main

import (
	"bufio"
	"fmt"
	"maxrepeats/solution"
	"os"
)

type IO struct {
	s *bufio.Scanner
	w *bufio.Writer
}

func NewIO() *IO {
	s := bufio.NewScanner(os.Stdin)
	s.Split(bufio.ScanLines)

	return &IO{
		s: s,
		w: bufio.NewWriter(os.Stdout),
	}
}

func (i *IO) Close() error {
	return i.w.Flush()
}

func (i *IO) ReadString() string {
	i.s.Scan()

	return i.s.Text()
}

func (i *IO) WriteRepeat(result int) {
	fmt.Fprintln(i.w, result)
}

func main() {
	i := NewIO()
	defer i.Close()

	s := i.ReadString()

	result := solution.MaxRepeats(s)

	i.WriteRepeat(result)
}
