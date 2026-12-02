package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

var (
	adj        [26]*ForwardList
	existsTask [26]bool
	state      [26]int
	cycle      = false
)

func init() {
	for i := 0; i < 26; i++ {
		adj[i] = NewForwardList()
	}
}

func dfs(start int) {
	st := NewStack(26)
	st.push(string(byte('A' + start)))
	state[start] = 1

	for !st.isEmpty() {
		u := int(st.peek()[0] - 'A')
		advanced := false

		cur := adj[u].getHead()
		for cur != nil {
			v := int(cur.value[0] - 'A')

			if state[v] == 0 {
				state[v] = 1
				st.push(cur.value)
				advanced = true
				break
			}
			if state[v] == 1 {
				cycle = true
				return
			}
			cur = cur.next
		}

		if !advanced {
			state[u] = 2
			st.pop()
		}
	}
}

func resetTask1() {
	for i := 0; i < 26; i++ {
		adj[i].clear()
		existsTask[i] = false
		state[i] = 0
	}
	cycle = false
}

func handleTask1Command(cmd string, args []string) bool {
	switch cmd {
	case "T1_RESET":
		resetTask1()
		return true

	case "T1_ADDTASK":
		if len(args) < 1 || len(args[0]) == 0 {
			return true
		}
		c := args[0][0]
		idx := int(c - 'A')
		if idx >= 0 && idx < 26 {
			existsTask[idx] = true
		}
		return true

	case "T1_DEP":
		if len(args) < 2 || len(args[0]) == 0 || len(args[1]) == 0 {
			return true
		}
		a := args[0][0]
		b := args[1][0]
		ai := int(a - 'A')
		bi := int(b - 'A')
		if ai >= 0 && ai < 26 && bi >= 0 && bi < 26 {
			if !existsTask[ai] {
				existsTask[ai] = true
			}
			if !existsTask[bi] {
				existsTask[bi] = true
			}
			adj[bi].pushBack(string(a))
		}
		return true

	case "T1_CHECK":
		for i := 0; i < 26; i++ {
			state[i] = 0
		}
		cycle = false
		for i := 0; i < 26; i++ {
			if existsTask[i] && state[i] == 0 {
				dfs(i)
			}
			if cycle {
				break
			}
		}
		if cycle {
			fmt.Println("Невозможно")
		} else {
			fmt.Println("Возможно")
		}
		return true
	}

	return false
}

func saveDependencyState(out io.Writer) {
	n := 0
	for i := 0; i < 26; i++ {
		if existsTask[i] {
			n++
		}
	}
	fmt.Fprintf(out, "Задача1 %d\n", n)
	for i := 0; i < 26; i++ {
		if existsTask[i] {
			fmt.Fprintf(out, "%c ", byte('A'+i))
		}
	}
	fmt.Fprint(out, "\n")

	e := 0
	for i := 0; i < 26; i++ {
		e += adj[i].getCount()
	}
	fmt.Fprintf(out, "Зависимости %d\n", e)
	for i := 0; i < 26; i++ {
		for cur := adj[i].getHead(); cur != nil; cur = cur.next {
			fmt.Fprintf(out, "%c %s ", byte('A'+i), cur.value)
		}
	}
	fmt.Fprint(out, "\n")
}

func loadDependencyState(scanner *bufio.Scanner) {
	if !scanner.Scan() {
		return
	}
	header1 := strings.Fields(scanner.Text())
	if len(header1) < 2 {
		return
	}
	n1, err1 := strconv.Atoi(header1[1])
	if err1 == nil && header1[0] == "Задача1" {
		if scanner.Scan() {
			tasks := strings.Fields(scanner.Text())
			for i := 0; i < n1 && i < len(tasks); i++ {
				if len(tasks[i]) > 0 {
					idx := int(tasks[i][0] - 'A')
					if idx >= 0 && idx < 26 {
						existsTask[idx] = true
					}
				}
			}
		}
	}

	if !scanner.Scan() {
		return
	}
	header2 := strings.Fields(scanner.Text())
	if len(header2) < 2 {
		return
	}
	n2, err2 := strconv.Atoi(header2[1])
	if err2 == nil && header2[0] == "Зависимости" {
		if scanner.Scan() {
			deps := strings.Fields(scanner.Text())
			for i := 0; i < n2 && (2*i+1) < len(deps); i++ {
				bStr := deps[2*i]
				aStr := deps[2*i+1]
				if len(bStr) > 0 && len(aStr) > 0 {
					bIdx := int(bStr[0] - 'A')
					if bIdx >= 0 && bIdx < 26 {
						adj[bIdx].pushBack(string(aStr[0]))
					}
				}
			}
		}
	}
}

