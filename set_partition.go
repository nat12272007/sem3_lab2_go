package main

import (
	"fmt"
	"sort"
	"strconv"
)

func partitionRec(nums []int, subsets [][]int, sums []int, target, index int) bool {
	if index == len(nums) {
		for _, s := range sums {
			if s != target {
				return false
			}
		}
		return true
	}
	num := nums[index]
	for i := 0; i < len(subsets); i++ {
		if sums[i]+num <= target {
			sums[i] += num
			subsets[i] = append(subsets[i], num)
			if partitionRec(nums, subsets, sums, target, index+1) {
				return true
			}
			sums[i] -= num
			subsets[i] = subsets[i][:len(subsets[i])-1]
		}
		if len(subsets[i]) == 0 {
			break
		}
	}
	return false
}

func tryPartition(nums []int, target int) bool {
	total := 0
	for _, x := range nums {
		total += x
	}
	if target <= 0 || total%target != 0 {
		return false
	}
	k := total / target
	if k < 2 {
		return false
	}

	subsets := make([][]int, k)
	sums := make([]int, k)
	sorted := make([]int, len(nums))
	copy(sorted, nums)
	sort.Sort(sort.Reverse(sort.IntSlice(sorted)))

	if partitionRec(sorted, subsets, sums, target, 0) {
		fmt.Printf("Найдено %d подмножеств с суммой %d:\n", k, target)
		for i := 0; i < k; i++ {
			fmt.Print("{ ")
			for _, x := range subsets[i] {
				fmt.Printf("%d ", x)
			}
			fmt.Println("}")
		}
		return true
	}
	return false
}

func handleTask3Command(s *Set, cmd string, args []string) bool {
	switch cmd {
	case "T3_ADD":
		if len(args) < 1 {
			return true
		}
		s.add(args[0])
		return true

	case "T3_CLEAR":
		s.clear()
		return true

	case "T3_PRINT":
		elems := s.getAll()
		fmt.Print("{ ")
		for cur := elems.getHead(); cur != nil; cur = cur.next {
			fmt.Printf("%s ", cur.value)
		}
		fmt.Println("}")
		return true

	case "T3_PARTITION":
		if len(args) < 1 {
			return true
		}
		target, err := strconv.Atoi(args[0])
		if err != nil {
			return true
		}
		elems := s.getAll()
		var nums []int
		for cur := elems.getHead(); cur != nil; cur = cur.next {
			if val, err := strconv.Atoi(cur.value); err == nil {
				nums = append(nums, val)
			}
		}
		if !tryPartition(nums, target) {
			fmt.Printf("Невозможно разбить на подмножества с суммой %d\n", target)
		}
		return true
	}
	return false
}

