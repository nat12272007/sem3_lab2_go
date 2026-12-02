package main

import (
	"fmt"
	"strconv"
)

type LNode struct {
	value string
	prev  *LNode
	next  *LNode
}

type DoublyList struct {
	head  *LNode
	tail  *LNode
	count int
}

func NewDoublyList() *DoublyList {
	return &DoublyList{}
}

func (dl *DoublyList) pushFront(value string) {
	node := &LNode{value: value, prev: nil, next: dl.head}
	if dl.head != nil {
		dl.head.prev = node
	} else {
		dl.tail = node
	}
	dl.head = node
	dl.count++
}

func (dl *DoublyList) pushBack(value string) {
	node := &LNode{value: value, prev: dl.tail, next: nil}
	if dl.tail != nil {
		dl.tail.next = node
	} else {
		dl.head = node
	}
	dl.tail = node
	dl.count++
}

func (dl *DoublyList) insertAfter(pos *LNode, value string) {
	if pos == nil {
		return
	}
	node := &LNode{value: value, prev: pos, next: pos.next}
	if pos.next != nil {
		pos.next.prev = node
	} else {
		dl.tail = node
	}
	pos.next = node
	dl.count++
}

func (dl *DoublyList) insertBefore(pos *LNode, value string) {
	if pos == nil {
		return
	}
	node := &LNode{value: value, prev: pos.prev, next: pos}
	if pos.prev != nil {
		pos.prev.next = node
	} else {
		dl.head = node
	}
	pos.prev = node
	dl.count++
}

func (dl *DoublyList) insertAfterValue(target, value string) bool {
	n := dl.find(target)
	if n == nil {
		return false
	}
	dl.insertAfter(n, value)
	return true
}

func (dl *DoublyList) insertBeforeValue(target, value string) bool {
	n := dl.find(target)
	if n == nil {
		return false
	}
	dl.insertBefore(n, value)
	return true
}

func (dl *DoublyList) popFront() {
	if dl.head == nil {
		return
	}
	dl.head = dl.head.next
	if dl.head != nil {
		dl.head.prev = nil
	} else {
		dl.tail = nil
	}
	dl.count--
}

func (dl *DoublyList) popBack() {
	if dl.tail == nil {
		return
	}
	dl.tail = dl.tail.prev
	if dl.tail != nil {
		dl.tail.next = nil
	} else {
		dl.head = nil
	}
	dl.count--
}

func (dl *DoublyList) removeNode(node *LNode) {
	if node == nil {
		return
	}
	if node.prev != nil {
		node.prev.next = node.next
	} else {
		dl.head = node.next
	}
	if node.next != nil {
		node.next.prev = node.prev
	} else {
		dl.tail = node.prev
	}
	dl.count--
}

func (dl *DoublyList) removeAfter(value string) bool {
	target := dl.find(value)
	if target != nil && target.next != nil {
		dl.removeNode(target.next)
		return true
	}
	return false
}

func (dl *DoublyList) removeBefore(value string) bool {
	target := dl.find(value)
	if target != nil && target.prev != nil {
		dl.removeNode(target.prev)
		return true
	}
	return false
}

func (dl *DoublyList) find(value string) *LNode {
	for cur := dl.head; cur != nil; cur = cur.next {
		if cur.value == value {
			return cur
		}
	}
	return nil
}

func (dl *DoublyList) contains(value string) bool {
	return dl.find(value) != nil
}

func (dl *DoublyList) removeByValue(value string) bool {
	node := dl.find(value)
	if node != nil {
		dl.removeNode(node)
		return true
	}
	return false
}

func (dl *DoublyList) getByIndex(index int) string {
	if index < 0 {
		return "ERROR"
	}
	cur := dl.head
	for i := 0; cur != nil && i < index; i++ {
		cur = cur.next
	}
	if cur != nil {
		return cur.value
	}
	return "ERROR"
}

func (dl *DoublyList) print() {
	fmt.Print("[")
	cur := dl.head
	first := true
	for cur != nil {
		if !first {
			fmt.Print(" <-> ")
		}
		fmt.Print(cur.value)
		cur = cur.next
		first = false
	}
	fmt.Println("]")
}

func (dl *DoublyList) printBack() {
	fmt.Print("[")
	cur := dl.tail
	first := true
	for cur != nil {
		if !first {
			fmt.Print(" <-> ")
		}
		fmt.Print(cur.value)
		cur = cur.prev
		first = false
	}
	fmt.Println("]")
}

func (dl *DoublyList) clear() {
	dl.head = nil
	dl.tail = nil
	dl.count = 0
}

func (dl *DoublyList) getCount() int {
	return dl.count
}

func (dl *DoublyList) getHead() *LNode {
	return dl.head
}

func handleDoublyListCommand(dl *DoublyList, cmd string, args []string) bool {
	switch cmd {
	case "LADDHEAD":
		if len(args) >= 2 {
			dl.pushFront(args[1])
		}
		return true
	case "LADDTAIL":
		if len(args) >= 2 {
			dl.pushBack(args[1])
		}
		return true
	case "LADDAFTER":
		if len(args) >= 3 {
			dl.insertAfterValue(args[1], args[2])
		}
		return true
	case "LADDBEFORE":
		if len(args) >= 3 {
			dl.insertBeforeValue(args[1], args[2])
		}
		return true
	case "LDELHEAD":
		if len(args) >= 1 {
			dl.popFront()
		}
		return true
	case "LDELTAIL":
		if len(args) >= 1 {
			dl.popBack()
		}
		return true
	case "LDELAFTER":
		if len(args) >= 2 {
			dl.removeAfter(args[1])
		}
		return true
	case "LDELBEFORE":
		if len(args) >= 2 {
			dl.removeBefore(args[1])
		}
		return true
	case "LDELVAL":
		if len(args) >= 2 {
			dl.removeByValue(args[1])
		}
		return true
	case "LGET":
		if len(args) >= 2 {
			idx, err := strconv.Atoi(args[1])
			if err == nil {
				fmt.Println(dl.getByIndex(idx))
			} else {
				fmt.Println("ERROR")
			}
		}
		return true
	case "LFIND":
		if len(args) >= 2 {
			if dl.contains(args[1]) {
				fmt.Println("TRUE")
			} else {
				fmt.Println("FALSE")
			}
		}
		return true
	case "LPRINTBACK":
		if len(args) >= 1 {
			dl.printBack()
		}
		return true
	}
	return false
}

