package main

import "fmt"

type FNode struct {
	Value string
	Next  *FNode
}

type ForwardList struct {
	head  *FNode
	tail  *FNode
	count int
}

func NewForwardList() *ForwardList {
	return &ForwardList{}
}

func (fl *ForwardList) PushFront(value string) {
	node := &FNode{Value: value, Next: fl.head}
	fl.head = node
	if fl.tail == nil {
		fl.tail = node
	}
	fl.count++
}

func (fl *ForwardList) PushBack(value string) {
	node := &FNode{Value: value}
	if fl.tail != nil {
		fl.tail.Next = node
	} else {
		fl.head = node
	}
	fl.tail = node
	fl.count++
}

func (fl *ForwardList) InsertAfter(prev *FNode, value string) {
	if prev == nil {
		return
	}
	node := &FNode{Value: value, Next: prev.Next}
	prev.Next = node
	if prev == fl.tail {
		fl.tail = node
	}
	fl.count++
}

func (fl *ForwardList) InsertBefore(target *FNode, value string) {
	if fl.head == target {
		fl.PushFront(value)
		return
	}
	prev := fl.head
	for prev != nil && prev.Next != target {
		prev = prev.Next
	}
	if prev != nil {
		fl.InsertAfter(prev, value)
	}
}

func (fl *ForwardList) InsertAfterValue(target, value string) bool {
	n := fl.Find(target)
	if n == nil {
		return false
	}
	fl.InsertAfter(n, value)
	return true
}

func (fl *ForwardList) InsertBeforeValue(target, value string) bool {
	n := fl.Find(target)
	if n == nil {
		return false
	}
	fl.InsertBefore(n, value)
	return true
}

func (fl *ForwardList) PopFront() {
	if fl.head == nil {
		return
	}
	fl.head = fl.head.Next
	if fl.head == nil {
		fl.tail = nil
	}
	fl.count--
}

func (fl *ForwardList) PopBack() {
	if fl.head == nil {
		return
	}
	if fl.head == fl.tail {
		fl.head = nil
		fl.tail = nil
		fl.count--
		return
	}
	prev := fl.head
	for prev.Next != fl.tail {
		prev = prev.Next
	}
	fl.tail = prev
	fl.tail.Next = nil
	fl.count--
}

func (fl *ForwardList) RemoveAfter(prev *FNode) {
	if prev == nil || prev.Next == nil {
		return
	}
	toDelete := prev.Next
	prev.Next = toDelete.Next
	if toDelete == fl.tail {
		fl.tail = prev
	}
	fl.count--
}

func (fl *ForwardList) RemoveBefore(target *FNode) {
	if fl.head == nil || fl.head == target {
		return
	}
	if fl.head.Next == target {
		fl.PopFront()
		return
	}
	prev := fl.head
	for prev.Next != nil && prev.Next.Next != target {
		prev = prev.Next
	}
	if prev.Next != nil {
		fl.RemoveAfter(prev)
	}
}

func (fl *ForwardList) RemoveAfterValue(target string) bool {
	n := fl.Find(target)
	if n == nil || n.Next == nil {
		return false
	}
	fl.RemoveAfter(n)
	return true
}

func (fl *ForwardList) RemoveBeforeValue(target string) bool {
	n := fl.Find(target)
	if n == nil || n == fl.head {
		return false
	}
	fl.RemoveBefore(n)
	return true
}

func (fl *ForwardList) Find(value string) *FNode {
	for cur := fl.head; cur != nil; cur = cur.Next {
		if cur.Value == value {
			return cur
		}
	}
	return nil
}

func (fl *ForwardList) Contains(value string) bool {
	return fl.Find(value) != nil
}

func (fl *ForwardList) RemoveByValue(value string) bool {
	if fl.head == nil {
		return false
	}
	if fl.head.Value == value {
		fl.PopFront()
		return true
	}
	prev := fl.head
	for prev.Next != nil && prev.Next.Value != value {
		prev = prev.Next
	}
	if prev.Next != nil {
		fl.RemoveAfter(prev)
		return true
	}
	return false
}

func (fl *ForwardList) GetByIndex(index int) string {
	if index < 0 {
		return "ERROR"
	}
	cur := fl.head
	for i := 0; cur != nil && i < index; i++ {
		cur = cur.Next
	}
	if cur != nil {
		return cur.Value
	}
	return "ERROR"
}

func (fl *ForwardList) Print() {
	fmt.Print("[")
	cur := fl.head
	first := true
	for cur != nil {
		if !first {
			fmt.Print(" -> ")
		}
		fmt.Print(cur.Value)
		cur = cur.Next
		first = false
	}
	fmt.Println("]")
}

func (fl *ForwardList) Clear() {
	fl.head = nil
	fl.tail = nil
	fl.count = 0
}

func (fl *ForwardList) GetCount() int  { return fl.count }
func (fl *ForwardList) GetHead() *FNode { return fl.head }

func handleForwardListCommand(fl *ForwardList, cmd string, sc *ScannerHelper) bool {
	switch cmd {
	case "FADDHEAD":
		sc.Next()
		if v, ok := sc.Next(); ok {
			fl.PushFront(v)
		}
		return true
	case "FADDTAIL":
		sc.Next()
		if v, ok := sc.Next(); ok {
			fl.PushBack(v)
		}
		return true
	case "FADDAFTER":
		sc.Next()
		t, ok1 := sc.Next()
		v, ok2 := sc.Next()
		if ok1 && ok2 {
			fl.InsertAfterValue(t, v)
		}
		return true
	case "FADDBEFORE":
		sc.Next()
		t, ok1 := sc.Next()
		v, ok2 := sc.Next()
		if ok1 && ok2 {
			fl.InsertBeforeValue(t, v)
		}
		return true
	case "FDELHEAD":
		sc.Next()
		fl.PopFront()
		return true
	case "FDELTAIL":
		sc.Next()
		fl.PopBack()
		return true
	case "FDELAFTER":
		sc.Next()
		if t, ok := sc.Next(); ok {
			fl.RemoveAfterValue(t)
		}
		return true
	case "FDELBEFORE":
		sc.Next()
		if t, ok := sc.Next(); ok {
			fl.RemoveBeforeValue(t)
		}
		return true
	case "FDELVAL":
		sc.Next()
		if v, ok := sc.Next(); ok {
			fl.RemoveByValue(v)
		}
		return true
	case "FGET":
		sc.Next()
		if i, ok := sc.NextInt(); ok {
			fmt.Println(fl.GetByIndex(i))
		}
		return true
	case "FFIND":
		sc.Next()
		if v, ok := sc.Next(); ok {
			if fl.Contains(v) {
				fmt.Println("TRUE")
			} else {
				fmt.Println("FALSE")
			}
		}
		return true
	}
	return false
}

