package main

import "bufio"
import "fmt"
import "errors"
import "io"
import "os"

func main() {
	r := bufio.NewReader(os.Stdin)
	w := bufio.NewWriter(os.Stdout)

	defer w.Flush()

	var alpha [26]int
	var max_alpha int

	for ;; {
		var s  string
		var err error
		
		_, err = fmt.Fscan(r, &s)
		if errors.Is(err, io.EOF) { 
			break ;
		} else if err != nil {
			fmt.Fprintf(w, "error - %s\n", err)
			os.Exit(1)
		}

		for _, c := range s {
			alpha[int(c) - 97]++

			if max_alpha < alpha[int(c) - 97] {
				max_alpha = alpha[int(c) - 97]
			}
		}
	}

	for i, val := range alpha {
		if max_alpha == val {
			fmt.Fprintf(w, "%c", i + 97)
		}
	}

	fmt.Fprintf(w, "\n")
}
