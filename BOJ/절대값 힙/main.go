package main

import "bufio"
import "fmt"
import "math"
import "os"

func main() {
	r := bufio.NewReader(os.Stdin)
	w := bufio.NewWriter(os.Stdout)

	defer w.Flush()

	//heapTest()

	var n int
	var heap *PriorityQueue

	fmt.Fscan(r, &n)

	heap = NewPriorityQueue(func(a, b interface{}) bool {
		aa := math.Abs(float64(a.(int)))
		bb := math.Abs(float64(b.(int)))
		
		if aa == bb { return a.(int) < b.(int) }
		
		return aa < bb
	})

	for i := 0; i < n; i++ {
		var v int

		fmt.Fscan(r, &v)
	
		if v == 0 {
			v := heap.Pop()
			
			if v == nil {
				fmt.Fprintf(w, "%d\n", 0)
			} else {
				fmt.Fprintf(w, "%d\n",v.(int))
			}
		} else {
			heap.Push(v)
		}
	}
}

const initialPriorityQueueSize = 128

type PriorityQueue struct {
	v    []interface{}
	cmp  func(a, b interface{}) bool
}

func NewPriorityQueue(cmp func(a, b interface{}) bool) *PriorityQueue {
	return &PriorityQueue{
		v    : make([]interface{}, 0, initialPriorityQueueSize),
		cmp  : cmp,
	}
}

func (p *PriorityQueue)Push(v interface{}) {
	p.v = append(p.v, v)
	
	for cur := len(p.v) - 1; cur > 0; {
		var t int

		t = (cur - 1) / 2
		if cur % 2 == 1 {
			t = (cur - 1) / 2
		} else {
			t = (cur - 2) / 2
		}
	
		if !p.cmp(p.v[cur], p.v[t]) {
			break 
		} else {
			p.v[cur], p.v[t] = p.v[t], p.v[cur]
			cur = t
		}
	}
}

func (p *PriorityQueue)Pop() interface{} {
	var v interface{}

	if len(p.v) == 0 { return nil }
	
	v = p.v[0]

	p.v[0] = p.v[len(p.v) - 1]
	p.v = p.v[:len(p.v) - 1]
	 
	for cur := 0; cur < len(p.v); {
		target := cur	
		l := cur * 2 + 1
		r := cur * 2 + 2

		if l < len(p.v) && p.cmp(p.v[l], p.v[target]) {
			target = l
		}

		if r < len(p.v) && p.cmp(p.v[r], p.v[target]) {
			target = r
		}

		if target == cur { break }

		p.v[target], p.v[cur] = p.v[cur], p.v[target]
		cur = target
	}

	return v
}

func (p *PriorityQueue)Top() interface{} {
	if len(p.v) == 0 { return nil }

	return p.v[0]
}

func (p *PriorityQueue)Size() int {
	return len(p.v)
}

func (p *PriorityQueue)IsEmpty() bool {
	return len(p.v) == 0
}

func (p *PriorityQueue)Clear() {
	p.v = make([]interface{}, 0, initialPriorityQueueSize)
}

func heapTest() {
	var minHeap *PriorityQueue

	minHeap = NewPriorityQueue(func (a, b interface{}) bool {
		return a.(int) < b.(int)
	})


	for i:= 9; i >= 0; i-- {
		minHeap.Push(i)
	}

	prev := minHeap.Top()
	for i := 0; i < 10; i++ {
		v := minHeap.Top()

		fmt.Printf("%d => %v\n", i, minHeap.v)	

		if prev.(int) > minHeap.Pop().(int) {
			panic(fmt.Sprintf("prev=%d, cur=%d\n", prev.(int), v.(int)))
		}

		prev = v
	}

	os.Exit(1)
}

