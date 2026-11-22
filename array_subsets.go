package main

import "fmt"

func handleTask4Command(arr *Array, cmd string, sc *ScannerHelper) bool {
	switch cmd {
	case "T4_ADD":
		if v, ok := sc.Next(); ok {
			arr.PushBack(v)
		}
		return true
	case "T4_CLEAR":
		arr.Clear()
		return true
	case "T4_SUBSETS":
		n := arr.Length()
		total := 1 << n
		fmt.Print("[")
		for mask := 0; mask < total; mask++ {
			if mask > 0 {
				fmt.Print(", ")
			}
			fmt.Print("{")
			first := true
			for i := 0; i < n; i++ {
				if (mask & (1 << i)) != 0 {
					if !first {
						fmt.Print(", ")
					}
					fmt.Print(arr.Get(i))
					first = false
				}
			}
			fmt.Print("}")
		}
		fmt.Println("]")
		return true
	}
	return false
}

