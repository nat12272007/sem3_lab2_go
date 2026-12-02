package main

import "fmt"

type Set struct {
	table *HashMapChaining
	count int
}

func NewSet() *Set {
	return &Set{
		table: NewHashMapChaining(1000),
		count: 0,
	}
}

func (s *Set) add(value string) bool {
	if s.table.contains(value) {
		return false
	}
	s.table.put(value, "")
	s.count++
	return true
}

func (s *Set) remove(value string) bool {
	if !s.table.remove(value) {
		return false
	}
	s.count--
	return true
}

func (s *Set) contains(value string) bool {
	return s.table.contains(value)
}

func (s *Set) size() int {
	return s.count
}

func (s *Set) getAll() *ForwardList {
	result := NewForwardList()
	s.table.getAllKeys(result)
	return result
}

func (s *Set) clear() {
	s.table.clear()
	s.count = 0
}

func handleSetCommand(s *Set, cmd string, args []string) bool {
	switch cmd {
	case "SETADD":
		if len(args) < 1 {
			return true
		}
		if s.add(args[0]) {
			fmt.Println("TRUE")
		} else {
			fmt.Println("FALSE")
		}
		return true
	case "SETDEL":
		if len(args) < 1 {
			return true
		}
		if s.remove(args[0]) {
			fmt.Println("TRUE")
		} else {
			fmt.Println("FALSE")
		}
		return true
	case "SET_AT":
		if len(args) < 1 {
			return true
		}
		if s.contains(args[0]) {
			fmt.Println("TRUE")
		} else {
			fmt.Println("FALSE")
		}
		return true
	case "SETPRINT":
		elems := s.getAll()
		fmt.Print("{ ")
		for cur := elems.getHead(); cur != nil; cur = cur.next {
			fmt.Printf("%s ", cur.value)
		}
		fmt.Println("}")
		return true
	}
	return false
}

