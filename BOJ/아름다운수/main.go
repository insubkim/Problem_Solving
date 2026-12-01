package main

import "bufio"
import "fmt"
import "os"

func main() {
	r := bufio.NewReader(os.Stdin)
	w := bufio.NewWriter(os.Stdout)

	defer w.Flush()

	var t int

	fmt.Fscan(r, &t)

	for i:= 0; i < t; i++ {
		var n int
		var num [10]bool
		var ans int

		fmt.Fscan(r, &n)

		for n > 0 {
			num[n % 10] = true
			n /= 10
		}

		for j := 0; j < 10; j++ {
			if num[j] { ans++ }
		}

		fmt.Fprint(w, ans, "\n")
	}
}
