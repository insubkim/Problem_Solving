package main

import "bufio"
import "fmt"
import "os"

var board [101][101]int
var bSize           int
var maxHeight       int

type coord struct {
	y int
	x int
}

func bfs() int {
	var maxSafeArea int
	
	// when rains 0
	maxSafeArea = 1

	for rain := 1; rain <= maxHeight; rain++ {
		var safeArea int
	
		// 1,1 ~ n,n bfs
		// if did not visited on new area, set safeArea + 1
		
		var visited [101][101]bool

		for i := 1; i <= bSize; i++ {
			for j := 1; j <= bSize; j++ {
				if visited[i][j] { continue }
				
				if board[i][j] <= rain { continue }

				safeArea++

				var queue []coord
				var c coord

				c = coord{ y: i, x: j }

				queue = append(queue, c)
				for ;; {
					var c coord

					if len(queue) == 0 { break }

					c = queue[0]
					queue = queue[1:]

					var dy = [4]int{-1, +0, +1, +0}
					var dx = [4]int{+0, +1, +0, -1}

					for k := 0; k < 4; k++ {
						var y, x int
						
						y = c.y + dy[k]
						x = c.x + dx[k]

						if y < 0 || y > bSize || x < 0 || x > bSize { continue}

						if board[y][x] <= rain { continue }
						
						if visited[y][x] { continue }

						queue = append(queue, coord{y, x})
						visited[y][x] = true
					}
				}
			}
		}

		if safeArea > maxSafeArea { maxSafeArea = safeArea }
	}
	return maxSafeArea
}

func main() {
	var r *bufio.Reader
	var w *bufio.Writer
	
	r = bufio.NewReader(os.Stdin)
	w = bufio.NewWriter(os.Stdout)
	defer w.Flush()

	fmt.Fscan(r, &bSize)

	for i := 1; i <= bSize; i++ {
		for j := 1; j <= bSize; j++ {
			var v int
			
			fmt.Fscan(r, &v)
			board[i][j] = v

			if v > maxHeight { maxHeight = v }
		}	
	}

	fmt.Fprint(w, bfs(), "\n")
}
