package main

import (
	"fmt"
	"strconv"
)

type FNode struct {
	value string
	next  *FNode
}

type ForwardList struct {
	head  *FNode
	tail  *FNode
	count int
}

func NewForwardList() *ForwardList {
	return &ForwardList{}
}

func (fl *ForwardList) pushFront(value string) {
	node := &FNode{value: value, next: fl.head}
	fl.head = node
	if fl.tail == nil {
		fl.tail = node
	}
	fl.count++
}

func (fl *ForwardList) pushBack(value string) {
	node := &FNode{value: value, next: nil}
	if fl.tail != nil {
		fl.tail.next = node
	} else {
		fl.head = node
	}
	fl.tail = node
	fl.count++
}

func (fl *ForwardList) insertAfter(prev *FNode, value string) {
	if prev == nil {
		return
	}
	node := &FNode{value: value, next: prev.next}
	prev.next = node
	if prev == fl.tail {
		fl.tail = node
	}
	fl.count++
}

func (fl *ForwardList) insertBefore(target *FNode, value string) {
	if fl.head == target {
		fl.pushFront(value)
		return
	}
	prev := fl.head
	for prev != nil && prev.next != target {
		prev = prev.next
	}
	if prev != nil {
		fl.insertAfter(prev, value)
	}
}

func (fl *ForwardList) insertAfterValue(target, value string) bool {
	n := fl.find(target)
	if n == nil {
		return false
	}
	fl.insertAfter(n, value)
	return true
}

func (fl *ForwardList) insertBeforeValue(target, value string) bool {
	n := fl.find(target)
	if n == nil {
		return false
	}
	fl.insertBefore(n, value)
	return true
}

func (fl *ForwardList) popFront() {
	if fl.head == nil {
		return
	}
	fl.head = fl.head.next
	if fl.head == nil {
		fl.tail = nil
	}
	fl.count--
}

func (fl *ForwardList) popBack() {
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
	for prev.next != fl.tail {
		prev = prev.next
	}
	fl.tail = prev
	fl.tail.next = nil
	fl.count--
}

func (fl *ForwardList) removeAfter(prev *FNode) {
	if prev == nil || prev.next == nil {
		return
	}
	toDelete := prev.next
	prev.next = toDelete.next
	if toDelete == fl.tail {
		fl.tail = prev
	}
	fl.count--
}

func (fl *ForwardList) removeBefore(target *FNode) {
	if fl.head == nil || fl.head == target {
		return
	}
	if fl.head.next == target {
		fl.popFront()
		return
	}
	prev := fl.head
	for prev.next != nil && prev.next.next != target {
		prev = prev.next
	}
	if prev.next != nil {
		fl.removeAfter(prev)
	}
}

func (fl *ForwardList) removeAfterValue(target string) bool {
	n := fl.find(target)
	if n == nil || n.next == nil {
		return false
	}
	fl.removeAfter(n)
	return true
}

func (fl *ForwardList) removeBeforeValue(target string) bool {
	n := fl.find(target)
	if n == nil || n == fl.head {
		return false
	}
	fl.removeBefore(n)
	return true
}

func (fl *ForwardList) find(value string) *FNode {
	for cur := fl.head; cur != nil; cur = cur.next {
		if cur.value == value {
			return cur
		}
	}
	return nil
}

func (fl *ForwardList) contains(value string) bool {
	return fl.find(value) != nil
}

func (fl *ForwardList) removeByValue(value string) bool {
	if fl.head == nil {
		return false
	}
	if fl.head.value == value {
		fl.popFront()
		return true
	}
	prev := fl.head
	for prev.next != nil && prev.next.value != value {
		prev = prev.next
	}
	if prev.next != nil {
		fl.removeAfter(prev)
		return true
	}
	return false
}

func (fl *ForwardList) getByIndex(index int) string {
	if index < 0 {
		return "ERROR"
	}
	cur := fl.head
	for i := 0; cur != nil && i < index; i++ {
		cur = cur.next
	}
	if cur != nil {
		return cur.value
	}
	return "ERROR"
}

func (fl *ForwardList) print() {
	fmt.Print("[")
	cur := fl.head
	first := true
	for cur != nil {
		if !first {
			fmt.Print(" -> ")
		}
		fmt.Print(cur.value)
		cur = cur.next
		first = false
	}
	fmt.Println("]")
}

func (fl *ForwardList) clear() {
	fl.head = nil
	fl.tail = nil
	fl.count = 0
}

func (fl *ForwardList) getCount() int {
	return fl.count
}

func (fl *ForwardList) getHead() *FNode {
	return fl.head
}

func handleForwardListCommand(fl *ForwardList, cmd string, args []string) bool {
	switch cmd {
	case "FADDHEAD":
		if len(args) >= 2 {
			fl.pushFront(args[1])
		}
		return true
	case "FADDTAIL":
		if len(args) >= 2 {
			fl.pushBack(args[1])
		}
		return true
	case "FADDAFTER":
		if len(args) >= 3 {
			fl.insertAfterValue(args[1], args[2])
		}
		return true
	case "FADDBEFORE":
		if len(args) >= 3 {
			fl.insertBeforeValue(args[1], args[2])
		}
		return true
	case "FDELHEAD":
		if len(args) >= 1 {
			fl.popFront()
		}
		return true
	case "FDELTAIL":
		if len(args) >= 1 {
			fl.popBack()
		}
		return true
	case "FDELAFTER":
		if len(args) >= 2 {
			fl.removeAfterValue(args[1])
		}
		return true
	case "FDELBEFORE":
		if len(args) >= 2 {
			fl.removeBeforeValue(args[1])
		}
		return true
	case "FDELVAL":
		if len(args) >= 2 {
			fl.removeByValue(args[1])
		}
		return true
	case "FGET":
		if len(args) >= 2 {
			idx, err := strconv.Atoi(args[1])
			if err == nil {
				fmt.Println(fl.getByIndex(idx))
			} else {
				fmt.Println("ERROR")
			}
		}
		return true
	case "FFIND":
		if len(args) >= 2 {
			if fl.contains(args[1]) {
				fmt.Println("TRUE")
			} else {
				fmt.Println("FALSE")
			}
		}
		return true
	}
	return false
}

