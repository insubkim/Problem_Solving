package main

import "bufio"
import "fmt"
import "os"

func main() {
	r := bufio.NewReader(os.Stdin)
	w := bufio.NewWriter(os.Stdout)

	defer w.Flush()

	var s int
	var t int

	for i := 0; i < 4; i++ {
		var k int
		fmt.Fscan(r, &k)
		s = s + k
	}
	
	for i := 0; i < 4; i++ {
		var k int
		fmt.Fscan(r, &k)
		t = t + k
	}

	if s >= t {
		fmt.Fprint(w, s, "\n")
	} else {
		fmt.Fprint(w, t, "\n")
	}
}
