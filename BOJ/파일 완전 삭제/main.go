package main

import "bufio"
import "fmt"
import "os"

func main() {
	r := bufio.NewReader(os.Stdin)
	w := bufio.NewWriter(os.Stdout)

	defer w.Flush()

	var n        int
	var before   string
	var after    string
	var inversed bool

	fmt.Fscan(r, &n)
	fmt.Fscan(r, &before)
	fmt.Fscan(r, &after)
	
	if len(before) == len(after) {
		inversed = true
		
		for i:= 0; i < len(before);  i++ {
			if before[i] == after[i] {
				inversed = false
				break
			}
		}
	}



	if before == after && n % 2 == 0 {
		fmt.Fprintf(w, "Deletion succeeded\n")
	} else if inversed && n % 2 == 1 {
		fmt.Fprintf(w, "Deletion succeeded\n")
	} else {
		fmt.Fprintf(w, "Deletion failed\n")
	}

}
