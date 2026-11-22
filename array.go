package main

import "fmt"

type Array struct {
	data []string
}

func NewArray(cap int) *Array {
	if cap <= 0 {
		cap = 4
	}
	return &Array{data: make([]string, 0, cap)}
}

func (a *Array) PushBack(value string) {
	a.data = append(a.data, value)
}

func (a *Array) PushAt(index int, value string) {
	if index < 0 || index > len(a.data) {
		return
	}
	a.data = append(a.data, "")
	copy(a.data[index+1:], a.data[index:])
	a.data[index] = value
}

func (a *Array) Get(index int) string {
	if index >= 0 && index < len(a.data) {
		return a.data[index]
	}
	return "ERROR"
}

func (a *Array) RemoveAt(index int) {
	if index < 0 || index >= len(a.data) {
		return
	}
	a.data = append(a.data[:index], a.data[index+1:]...)
}

func (a *Array) Set(index int, value string) {
	if index >= 0 && index < len(a.data) {
		a.data[index] = value
	}
}

func (a *Array) Length() int {
	return len(a.data)
}

func (a *Array) GetSize() int {
	return len(a.data)
}

func (a *Array) GetElement(index int) string {
	return a.data[index]
}

func (a *Array) Clear() {
	a.data = a.data[:0]
}

func (a *Array) Print() {
	fmt.Print("[")
	for i, v := range a.data {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(v)
	}
	fmt.Println("]")
}

func handleArrayCommand(arr *Array, cmd string, sc *ScannerHelper) bool {
	switch cmd {
	case "MPUSH":
		sc.Next() // name
		v, ok := sc.Next()
		if ok {
			arr.PushBack(v)
		}
		return true
	case "MINSERT":
		sc.Next()
		idx, ok1 := sc.NextInt()
		v, ok2 := sc.Next()
		if ok1 && ok2 {
			arr.PushAt(idx, v)
		}
		return true
	case "MGET":
		sc.Next()
		idx, ok := sc.NextInt()
		if ok {
			fmt.Println(arr.Get(idx))
		}
		return true
	case "MSET":
		sc.Next()
		idx, ok1 := sc.NextInt()
		v, ok2 := sc.Next()
		if ok1 && ok2 {
			arr.Set(idx, v)
		}
		return true
	case "MDEL":
		sc.Next()
		idx, ok := sc.NextInt()
		if ok {
			arr.RemoveAt(idx)
		}
		return true
	case "MLEN":
		sc.Next()
		fmt.Println(arr.Length())
		return true
	}
	return false
}

