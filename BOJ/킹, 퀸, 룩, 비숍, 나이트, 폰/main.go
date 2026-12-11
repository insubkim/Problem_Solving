package main

import "bufio"
import "fmt"
import "os"

func main() {
	r := bufio.NewReader(os.Stdin)
	w := bufio.NewWriter(os.Stdout)

	defer w.Flush()

	var v   int
	var res int
	
	for i := 0; i < 2; i++ {
		fmt.Fscan(r, &v)
		res = v - 1
		fmt.Fprint(w, -res, " ")
	}

	for i := 0; i < 3; i++ {
		fmt.Fscan(r, &v)
		res = v - 2
		fmt.Fprint(w, -res, " ")
	}


	fmt.Fscan(r, &v)
	res = v - 8
	fmt.Fprint(w, -res, "\n")

}
