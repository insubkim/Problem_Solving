package main

import "bufio"
import "fmt"
import "os"

func main() {
	r := bufio.NewReader(os.Stdin)
	w := bufio.NewWriter(os.Stdout)

	defer w.Flush()

	var ban [26]bool
	var ban_str string
	var s string
	var censored_s []rune

	// fmt.Fscan(r, &ban_str)
	ban_str = "CAMBRIDGE"
	fmt.Fscan(r, &s)
	for _, c := range ban_str {
		ban[c - 'A'] = true
	}

	for _, c := range s {
		if ban[c - 'A'] { continue }
		
		censored_s = append(censored_s, c)
	}

	fmt.Fprintf(w, "%s\n", string(censored_s))
}
