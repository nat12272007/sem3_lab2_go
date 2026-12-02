package main

import "fmt"

func generateSubsets(arr *Array, index int, current *Stack, first *bool) {
	if index == arr.length() {
		if !*first {
			fmt.Print(", ")
		}
		fmt.Print("{")
		for i := 0; i <= current.getTop(); i++ {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Print(current.getElement(i))
		}
		fmt.Print("}")
		*first = false
		return
	}

	generateSubsets(arr, index+1, current, first)

	current.push(arr.get(index))
	generateSubsets(arr, index+1, current, first)
	current.pop() // откат
}

func handleTask4Command(arr *Array, cmd string, args []string) bool {
	switch cmd {
	case "T4_ADD":
		if len(args) < 1 {
			return true
		}
		arr.pushBack(args[0])
		return true

	case "T4_CLEAR":
		arr.clear()
		return true

	case "T4_SUBSETS":
		current := NewStack(4)
		first := true
		fmt.Print("[")
		generateSubsets(arr, 0, current, &first)
		fmt.Println("]")
		return true
	}
	return false
}

