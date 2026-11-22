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
		capacity: cap,
	}
}

func (q *Queue) Push(value string) {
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

func (q *Queue) Pop() bool {
	if q.count == 0 {
		return false
	}
	q.frontIdx = (q.frontIdx + 1) % q.capacity
	q.count--
	return true
}

func (q *Queue) PopValue() (string, bool) {
	if q.count == 0 {
		return "", false
	}
	out := q.data[q.frontIdx]
	q.frontIdx = (q.frontIdx + 1) % q.capacity
	q.count--
	return out, true
}

func (q *Queue) Peek() string {
	if q.count > 0 {
		return q.data[q.frontIdx]
	}
	return "ERROR"
}

func (q *Queue) Print() {
	fmt.Print("Очередь(начало->конец): [")
	for i := 0; i < q.count; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(q.data[(q.frontIdx+i)%q.capacity])
	}
	fmt.Println("]")
}

func (q *Queue) Clear() {
	q.frontIdx = 0
	q.backIdx = 0
	q.count = 0
}

func (q *Queue) GetCount() int          { return q.count }
func (q *Queue) GetElement(i int) string { return q.data[(q.frontIdx+i)%q.capacity] }

func handleQueueCommand(q *Queue, cmd string, sc *ScannerHelper) bool {
	switch cmd {
	case "QPUSH":
		sc.Next()
		if v, ok := sc.Next(); ok {
			q.Push(v)
		}
		return true
	case "QPOP":
		sc.Next()
		if val, ok := q.PopValue(); ok {
			fmt.Println(val)
		}
		return true
	case "QPEEK":
		sc.Next()
		fmt.Println(q.Peek())
		return true
	}
	return false
}

