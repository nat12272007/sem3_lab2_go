package main

import "fmt"

type Set struct {
	list  *ForwardList
	count int
}

func NewSet() *Set {
	return &Set{list: NewForwardList()}
}

func (s *Set) Add(value string) bool {
	if s.list.Contains(value) {
		return false
	}
	s.list.PushBack(value)
	s.count++
	return true
}

func (s *Set) Remove(value string) bool {
	if s.list.RemoveByValue(value) {
		s.count--
		return true
	}
	return false
}

func (s *Set) Contains(value string) bool {
	return s.list.Contains(value)
}

func (s *Set) Size() int {
	return s.count
}

func (s *Set) GetAll() []string {
	out := make([]string, 0, s.count)
	for cur := s.list.GetHead(); cur != nil; cur = cur.Next {
		out = append(out, cur.Value)
	}
	return out
}

func (s *Set) Clear() {
	s.list.Clear()
	s.count = 0
}

func handleSetCommand(s *Set, cmd string, sc *ScannerHelper) bool {
	switch cmd {
	case "SETADD":
		v, ok := sc.Next()
		if !ok {
			return true
		}
		if s.Add(v) {
			fmt.Println("TRUE")
		} else {
			fmt.Println("FALSE")
		}
		return true
	case "SETDEL":
		v, ok := sc.Next()
		if !ok {
			return true
		}
		if s.Remove(v) {
			fmt.Println("TRUE")
		} else {
			fmt.Println("FALSE")
		}
		return true
	case "SET_AT":
		v, ok := sc.Next()
		if !ok {
			return true
		}
		if s.Contains(v) {
			fmt.Println("TRUE")
		} else {
			fmt.Println("FALSE")
		}
		return true
	case "SETPRINT":
		elems := s.GetAll()
		fmt.Print("{ ")
		for _, e := range elems {
			fmt.Print(e + " ")
		}
		fmt.Println("}")
		return true
	}
	return false
}

