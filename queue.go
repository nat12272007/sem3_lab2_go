package main

import "fmt"

type Queue struct {
	data     []string
	frontIdx int
	backIdx  int
	count    int
	capacity int
}

func NewQueue(cap int) *Queue {
	if cap <= 0 {
		cap = 4
	}
	return &Queue{
		data:     make([]string, cap),
		frontIdx: 0,
		backIdx:  0,
		count:    0,
		capacity: cap,
	}
}

func (q *Queue) push(value string) {
	if q.count == q.capacity {
		newCap := q.capacity * 2
		nd := make([]string, newCap)
		for i := 0; i < q.count; i++ {
			nd[i] = q.data[(q.frontIdx+i)%q.capacity]
		}
		q.data = nd
		q.capacity = newCap
		q.frontIdx = 0
		q.backIdx = q.count
	}
	q.data[q.backIdx] = value
	q.backIdx = (q.backIdx + 1) % q.capacity
	q.count++
}

func (q *Queue) pop() bool {
	if q.count == 0 {
		return false
	}
	q.data[q.frontIdx] = ""
	q.frontIdx = (q.frontIdx + 1) % q.capacity
	q.count--
	return true
}

func (q *Queue) popValue() (string, bool) {
	if q.count == 0 {
		return "", false
	}
	out := q.data[q.frontIdx]
	q.data[q.frontIdx] = ""
	q.frontIdx = (q.frontIdx + 1) % q.capacity
	q.count--
	return out, true
}

func (q *Queue) peek() string {
	if q.count > 0 {
		return q.data[q.frontIdx]
	}
	return "ERROR"
}

func (q *Queue) print() {
	fmt.Print("Очередь(начало->конец): [")
	for i := 0; i < q.count; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(q.data[(q.frontIdx+i)%q.capacity])
	}
	fmt.Println("]")
}

func (q *Queue) clear() {
	for i := 0; i < q.capacity; i++ {
		q.data[i] = ""
	}
	q.frontIdx = 0
	q.backIdx = 0
	q.count = 0
}

func (q *Queue) getCount() int {
	return q.count
}

func (q *Queue) getElement(i int) string {
	return q.data[(q.frontIdx+i)%q.capacity]
}

func handleQueueCommand(q *Queue, cmd string, args []string) bool {
	switch cmd {
	case "QPUSH":
		if len(args) >= 2 {
			q.push(args[1])
		}
		return true
	case "QPOP":
		if len(args) >= 1 {
			if val, ok := q.popValue(); ok {
				fmt.Println(val)
			}
		}
		return true
	case "QPEEK":
		if len(args) >= 1 {
			fmt.Println(q.peek())
		}
		return true
	}
	return false
}

