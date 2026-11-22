package main

import (
	"fmt"
	"io"
)

var (
	adj        [26]*ForwardList
	existsTask [26]bool
	taskState  [26]int
	hasCycle   bool
)

func init() {
	for i := 0; i < 26; i++ {
		adj[i] = NewForwardList()
	}
}

func dfsTask(u int) {
	if taskState[u] == 1 {
		hasCycle = true
		return
	}
	if taskState[u] == 2 {
		return
	}
	taskState[u] = 1
	for cur := adj[u].GetHead(); cur != nil; cur = cur.Next {
		v := cur.Value[0]
		dfsTask(int(v - 'A'))
		if hasCycle {
			return
		}
	}
	taskState[u] = 2
}

func resetTask1() {
	for i := 0; i < 26; i++ {
		adj[i].Clear()
		existsTask[i] = false
		taskState[i] = 0
	}
	hasCycle = false
}

func handleTask1Command(cmd string, sc *ScannerHelper) bool {
	switch cmd {
	case "T1_RESET":
		resetTask1()
		return true
	case "T1_ADDTASK":
		s, ok := sc.Next()
		if !ok || len(s) == 0 {
			return true
		}
		idx := int(s[0] - 'A')
		if idx >= 0 && idx < 26 {
			existsTask[idx] = true
		}
		return true
	case "T1_DEP":
		sa, ok1 := sc.Next()
		sb, ok2 := sc.Next()
		if !ok1 || !ok2 || len(sa) == 0 || len(sb) == 0 {
			return true
		}
		ai, bi := int(sa[0]-'A'), int(sb[0]-'A')
		if ai >= 0 && ai < 26 && bi >= 0 && bi < 26 {
			existsTask[ai] = true
			existsTask[bi] = true
			adj[bi].PushBack(string(sa[0]))
		}
		return true
	case "T1_CHECK":
		for i := 0; i < 26; i++ {
			taskState[i] = 0
		}
		hasCycle = false
		for i := 0; i < 26; i++ {
			if existsTask[i] && taskState[i] == 0 {
				dfsTask(i)
			}
			if hasCycle {
				break
			}
		}
		if hasCycle {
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
			fmt.Fprintf(out, "%c ", 'A'+i)
		}
	}
	fmt.Fprintln(out)

	e := 0
	for i := 0; i < 26; i++ {
		e += adj[i].GetCount()
	}
	fmt.Fprintf(out, "Зависимости %d\n", e)
	for i := 0; i < 26; i++ {
		for cur := adj[i].GetHead(); cur != nil; cur = cur.Next {
			fmt.Fprintf(out, "%c %s ", 'A'+i, cur.Value)
		}
	}
	fmt.Fprintln(out)
}

func loadDependencyState(sc *ScannerHelper) {
	t, ok := sc.Next()
	n, ok2 := sc.NextInt()
	if !ok || !ok2 {
		return
	}
	if t == "Задача1" {
		for i := 0; i < n; i++ {
			if c, ok := sc.Next(); ok && len(c) > 0 {
				existsTask[c[0]-'A'] = true
			}
		}
	}
	t2, ok3 := sc.Next()
	n2, ok4 := sc.NextInt()
	if !ok3 || !ok4 {
		return
	}
	if t2 == "Зависимости" {
		for i := 0; i < n2; i++ {
			b, okB := sc.Next()
			a, okA := sc.Next()
			if okB && okA && len(b) > 0 && len(a) > 0 {
				adj[b[0]-'A'].PushBack(string(a[0]))
			}
		}
	}
}

