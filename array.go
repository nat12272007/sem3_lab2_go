package main

import (
	"fmt"
	"strconv"
)

type Array struct {
	data     []string
	size     int
	capacity int
}

func NewArray(cap int) *Array {
	if cap <= 0 {
		cap = 4
	}
	return &Array{
		data:     make([]string, cap),
		size:     0,
		capacity: cap,
	}
}

func (a *Array) ensureCapacity(needed int) {
	if needed <= a.capacity {
		return
	}
	for a.capacity < needed {
		a.capacity *= 2
	}
	newData := make([]string, a.capacity)
	for i := 0; i < a.size; i++ {
		newData[i] = a.data[i]
	}
	a.data = newData
}

func (a *Array) pushBack(value string) {
	a.ensureCapacity(a.size + 1)
	a.data[a.size] = value
	a.size++
}

func (a *Array) pushAt(index int, value string) {
	if index < 0 || index > a.size {
		return
	}
	a.ensureCapacity(a.size + 1)
	for i := a.size; i > index; i-- {
		a.data[i] = a.data[i-1]
	}
	a.data[index] = value
	a.size++
}

func (a *Array) get(index int) string {
	if index >= 0 && index < a.size {
		return a.data[index]
	}
	return "ERROR"
}

func (a *Array) removeAt(index int) {
	if index < 0 || index >= a.size {
		return
	}
	for i := index; i < a.size-1; i++ {
		a.data[i] = a.data[i+1]
	}
	a.data[a.size-1] = ""
	a.size--
}

func (a *Array) set(index int, value string) {
	if index >= 0 && index < a.size {
		a.data[index] = value
	}
}

func (a *Array) length() int {
	return a.size
}

func (a *Array) print() {
	fmt.Print("[")
	for i := 0; i < a.size; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(a.data[i])
	}
	fmt.Println("]")
}

func (a *Array) clear() {
	for i := 0; i < a.size; i++ {
		a.data[i] = ""
	}
	a.size = 0
}

func (a *Array) getSize() int {
	return a.size
}

func (a *Array) getElement(index int) string {
	return a.data[index]
}

func handleArrayCommand(arr *Array, cmd string, args []string) bool {
	switch cmd {
	case "MPUSH":
		if len(args) >= 2 {
			arr.pushBack(args[1])
		}
		return true
	case "MINSERT":
		if len(args) >= 3 {
			idx, err := strconv.Atoi(args[1])
			if err == nil {
				arr.pushAt(idx, args[2])
			}
		}
		return true
	case "MGET":
		if len(args) >= 2 {
			idx, err := strconv.Atoi(args[1])
			if err == nil {
				fmt.Println(arr.get(idx))
			} else {
				fmt.Println("ERROR")
			}
		}
		return true
	case "MSET":
		if len(args) >= 3 {
			idx, err := strconv.Atoi(args[1])
			if err == nil {
				arr.set(idx, args[2])
			}
		}
		return true
	case "MDEL":
		if len(args) >= 2 {
			idx, err := strconv.Atoi(args[1])
			if err == nil {
				arr.removeAt(idx)
			}
		}
		return true
	case "MLEN":
		if len(args) >= 1 {
			fmt.Println(arr.length())
		}
		return true
	}
	return false
}

