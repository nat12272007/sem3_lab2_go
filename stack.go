package main

import "fmt"

type Stack struct {
	data []string
}

func NewStack(cap int) *Stack {
	if cap <= 0 {
		cap = 4
	}
	return &Stack{data: make([]string, 0, cap)}
}

func (s *Stack) Push(value string) {
	s.data = append(s.data, value)
}

func (s *Stack) Pop() bool {
	if len(s.data) == 0 {
		return false
	}
	s.data = s.data[:len(s.data)-1]
	return true
}

func (s *Stack) PopValue() (string, bool) {
	if len(s.data) == 0 {
		return "", false
	}
	val := s.data[len(s.data)-1]
	s.data = s.data[:len(s.data)-1]
	return val, true
}

func (s *Stack) Peek() string {
	if len(s.data) == 0 {
		return "ERROR"
	}
	return s.data[len(s.data)-1]
}

func (s *Stack) Print() {
	fmt.Print("Стек(верхушка->конец): [")
	for i := len(s.data) - 1; i >= 0; i-- {
		if i != len(s.data)-1 {
			fmt.Print(", ")
		}
		fmt.Print(s.data[i])
	}
	fmt.Println("]")
}

func (s *Stack) Clear() {
	s.data = s.data[:0]
}

func (s *Stack) GetTop() int            { return len(s.data) - 1 }
func (s *Stack) GetElement(idx int) string { return s.data[idx] }

func handleStackCommand(stk *Stack, cmd string, sc *ScannerHelper) bool {
	switch cmd {
	case "SPUSH":
		sc.Next()
		if v, ok := sc.Next(); ok {
			stk.Push(v)
		}
		return true
	case "SPOP":
		sc.Next()
		if val, ok := stk.PopValue(); ok {
			fmt.Println(val)
		}
		return true
	case "SPEEK":
		sc.Next()
		fmt.Println(stk.Peek())
		return true
	}
	return false
}

