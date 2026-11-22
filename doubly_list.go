package main

import "fmt"

type LNode struct {
	Value string
	Prev  *LNode
	Next  *LNode
}

type DoublyList struct {
	head  *LNode
	tail  *LNode
	count int
}

func NewDoublyList() *DoublyList {
	return &DoublyList{}
}

func (dl *DoublyList) PushFront(value string) {
	node := &LNode{Value: value, Next: dl.head}
	if dl.head != nil {
		dl.head.Prev = node
	} else {
		dl.tail = node
	}
	dl.head = node
	dl.count++
}

func (dl *DoublyList) PushBack(value string) {
	node := &LNode{Value: value, Prev: dl.tail}
	if dl.tail != nil {
		dl.tail.Next = node
	} else {
		dl.head = node
	}
	dl.tail = node
	dl.count++
}

func (dl *DoublyList) InsertAfter(pos *LNode, value string) {
	if pos == nil {
		return
	}
	node := &LNode{Value: value, Prev: pos, Next: pos.Next}
	if pos.Next != nil {
		pos.Next.Prev = node
	} else {
		dl.tail = node
	}
	pos.Next = node
	dl.count++
}

func (dl *DoublyList) InsertBefore(pos *LNode, value string) {
	if pos == nil {
		return
	}
	node := &LNode{Value: value, Prev: pos.Prev, Next: pos}
	if pos.Prev != nil {
		pos.Prev.Next = node
	} else {
		dl.head = node
	}
	pos.Prev = node
	dl.count++
}

func (dl *DoublyList) InsertAfterValue(target, value string) bool {
	n := dl.Find(target)
	if n == nil {
		return false
	}
	dl.InsertAfter(n, value)
	return true
}

func (dl *DoublyList) InsertBeforeValue(target, value string) bool {
	n := dl.Find(target)
	if n == nil {
		return false
	}
	dl.InsertBefore(n, value)
	return true
}

func (dl *DoublyList) PopFront() {
	if dl.head == nil {
		return
	}
	dl.head = dl.head.Next
	if dl.head != nil {
		dl.head.Prev = nil
	} else {
		dl.tail = nil
	}
	dl.count--
}

func (dl *DoublyList) PopBack() {
	if dl.tail == nil {
		return
	}
	dl.tail = dl.tail.Prev
	if dl.tail != nil {
		dl.tail.Next = nil
	} else {
		dl.head = nil
	}
	dl.count--
}

func (dl *DoublyList) RemoveNode(node *LNode) {
	if node == nil {
		return
	}
	if node.Prev != nil {
		node.Prev.Next = node.Next
	} else {
		dl.head = node.Next
	}
	if node.Next != nil {
		node.Next.Prev = node.Prev
	} else {
		dl.tail = node.Prev
	}
	dl.count--
}

func (dl *DoublyList) RemoveAfter(value string) bool {
	target := dl.Find(value)
	if target != nil && target.Next != nil {
		dl.RemoveNode(target.Next)
		return true
	}
	return false
}

func (dl *DoublyList) RemoveBefore(value string) bool {
	target := dl.Find(value)
	if target != nil && target.Prev != nil {
		dl.RemoveNode(target.Prev)
		return true
	}
	return false
}

func (dl *DoublyList) Find(value string) *LNode {
	for cur := dl.head; cur != nil; cur = cur.Next {
		if cur.Value == value {
			return cur
		}
	}
	return nil
}

func (dl *DoublyList) Contains(value string) bool {
	return dl.Find(value) != nil
}

func (dl *DoublyList) RemoveByValue(value string) bool {
	node := dl.Find(value)
	if node != nil {
		dl.RemoveNode(node)
		return true
	}
	return false
}

func (dl *DoublyList) GetByIndex(index int) string {
	if index < 0 {
		return "ERROR"
	}
	cur := dl.head
	for i := 0; cur != nil && i < index; i++ {
		cur = cur.Next
	}
	if cur != nil {
		return cur.Value
	}
	return "ERROR"
}

func (dl *DoublyList) Print() {
	fmt.Print("[")
	cur := dl.head
	first := true
	for cur != nil {
		if !first {
			fmt.Print(" <-> ")
		}
		fmt.Print(cur.Value)
		cur = cur.Next
		first = false
	}
	fmt.Println("]")
}

func (dl *DoublyList) PrintBack() {
	fmt.Print("[")
	cur := dl.tail
	first := true
	for cur != nil {
		if !first {
			fmt.Print(" <-> ")
		}
		fmt.Print(cur.Value)
		cur = cur.Prev
		first = false
	}
	fmt.Println("]")
}

func (dl *DoublyList) Clear() {
	dl.head = nil
	dl.tail = nil
	dl.count = 0
}

func (dl *DoublyList) GetCount() int  { return dl.count }
func (dl *DoublyList) GetHead() *LNode { return dl.head }

func handleDoublyListCommand(dl *DoublyList, cmd string, sc *ScannerHelper) bool {
	switch cmd {
	case "LADDHEAD":
		sc.Next()
		if v, ok := sc.Next(); ok {
			dl.PushFront(v)
		}
		return true
	case "LADDTAIL":
		sc.Next()
		if v, ok := sc.Next(); ok {
			dl.PushBack(v)
		}
		return true
	case "LADDAFTER":
		sc.Next()
		t, ok1 := sc.Next()
		v, ok2 := sc.Next()
		if ok1 && ok2 {
			dl.InsertAfterValue(t, v)
		}
		return true
	case "LADDBEFORE":
		sc.Next()
		t, ok1 := sc.Next()
		v, ok2 := sc.Next()
		if ok1 && ok2 {
			dl.InsertBeforeValue(t, v)
		}
		return true
	case "LDELHEAD":
		sc.Next()
		dl.PopFront()
		return true
	case "LDELTAIL":
		sc.Next()
		dl.PopBack()
		return true
	case "LDELAFTER":
		sc.Next()
		if t, ok := sc.Next(); ok {
			dl.RemoveAfter(t)
		}
		return true
	case "LDELBEFORE":
		sc.Next()
		if t, ok := sc.Next(); ok {
			dl.RemoveBefore(t)
		}
		return true
	case "LDELVAL":
		sc.Next()
		if v, ok := sc.Next(); ok {
			dl.RemoveByValue(v)
		}
		return true
	case "LGET":
		sc.Next()
		if i, ok := sc.NextInt(); ok {
			fmt.Println(dl.GetByIndex(i))
		}
		return true
	case "LFIND":
		sc.Next()
		if v, ok := sc.Next(); ok {
			if dl.Contains(v) {
				fmt.Println("TRUE")
			} else {
				fmt.Println("FALSE")
			}
		}
		return true
	case "LPRINTBACK":
		sc.Next()
		dl.PrintBack()
		return true
	}
	return false
}

