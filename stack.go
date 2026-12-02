package main

import "fmt"

type Stack struct {
	data     []string
	top      int
	capacity int
}

func NewStack(cap int) *Stack {
	if cap <= 0 {
		cap = 4
	}
	return &Stack{
		data:     make([]string, cap),
		top:      -1,
		capacity: cap,
	}
}

func (s *Stack) isEmpty() bool {
	return s.top < 0
}

func (s *Stack) push(value string) {
	if s.top+1 >= s.capacity {
		s.capacity *= 2
		nd := make([]string, s.capacity)
		for i := 0; i <= s.top; i++ {
			nd[i] = s.data[i]
		}
		s.data = nd
	}
	s.top++
	s.data[s.top] = value
}

func (s *Stack) pop() bool {
	if s.top < 0 {
		return false
	}
	s.data[s.top] = ""
	s.top--
	return true
}

func (s *Stack) popValue() (string, bool) {
	if s.top < 0 {
		return "", false
	}
	out := s.data[s.top]
	s.data[s.top] = ""
	s.top--
	return out, true
}

func (s *Stack) peek() string {
	if s.top >= 0 {
		return s.data[s.top]
	}
	return "ERROR"
}

func (s *Stack) print() {
	fmt.Print("Стек(верхушка->конец): [")
	for i := s.top; i >= 0; i-- {
		if i != s.top {
			fmt.Print(", ")
		}
		fmt.Print(s.data[i])
	}
	fmt.Println("]")
}

func (s *Stack) clear() {
	for i := 0; i <= s.top; i++ {
		s.data[i] = ""
	}
	s.top = -1
}

func (s *Stack) getTop() int {
	return s.top
}

func (s *Stack) getElement(index int) string {
	return s.data[index]
}

func handleStackCommand(stk *Stack, cmd string, args []string) bool {
	switch cmd {
	case "SPUSH":
		if len(args) >= 2 {
			stk.push(args[1])
		}
		return true
	case "SPOP":
		if len(args) >= 1 {
			if val, ok := stk.popValue(); ok {
				fmt.Println(val)
			}
		}
		return true
	case "SPEEK":
		if len(args) >= 1 {
			fmt.Println(stk.peek())
		}
		return true
	}
	return false
}

