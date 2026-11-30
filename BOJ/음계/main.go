package main

import "bufio"
import "fmt"
import "os"

func main() {
	r := bufio.NewReader(os.Stdin)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()

	var scale [8]int

	var asc = true
	var desc = true
	for i:= 0; i <8; i++ {
		var s int

		fmt.Fscan(r, &s)
		scale[i] = s

		if i > 0 {
			if scale[i] < scale[i - 1] && asc {
				asc = false
			}

			if scale[i] > scale[i - 1] && desc {
				desc = false
			}
		}
		//fmt.Fprint(w, i, scale[i], asc, desc, "\n")
	}

	if asc { 
		fmt.Fprint(w, "ascending\n") 
	} else if desc {
		fmt.Fprint(w, "descending\n")
	} else {
		fmt.Fprint(w, "mixed\n")
	}
}
