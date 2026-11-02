package main

import (
	"fmt"
	"strings"
)

// readInput 从键盘读入全部数据，返回给 NewSystem 构造
func readInput() (resources []string, total []int, max, allocation [][]int) {
	var n, m int
	fmt.Print("请输入进程数 n: ")
	fmt.Scan(&n)
	fmt.Print("请输入资源种类数 m: ")
	fmt.Scan(&m)

	// 资源名：A、B、C ... 超出 26 个用 R27、R28
	resources = make([]string, m)
	for j := 0; j < m; j++ {
		if j < 26 {
			resources[j] = string(rune('A' + j))
		} else {
			resources[j] = fmt.Sprintf("R%d", j+1)
		}
	}

	// 资源总量
	total = make([]int, m)
	fmt.Println("\n请输入每种资源的总量:")
	for j := 0; j < m; j++ {
		fmt.Printf("  资源 %s 的总量: ", resources[j])
		fmt.Scan(&total[j])
	}

	// 各进程 Max 和 Allocation
	max = make([][]int, n)
	allocation = make([][]int, n)
	for i := 0; i < n; i++ {
		max[i] = make([]int, m)
		allocation[i] = make([]int, m)

		fmt.Printf("\n进程 P%d 的最大需求 Max:\n", i+1)
		for j := 0; j < m; j++ {
			fmt.Printf("  资源 %s: ", resources[j])
			fmt.Scan(&max[i][j])
		}
		fmt.Printf("进程 P%d 的已分配 Allocation（初始可为 0）:\n", i+1)
		for j := 0; j < m; j++ {
			fmt.Printf("  资源 %s: ", resources[j])
			fmt.Scan(&allocation[i][j])
		}
	}
	return
}

// PrintState 打印当前系统状态
func (s *System) PrintState() {
	fmt.Println("\n=== 当前系统状态 ===")
	fmt.Print("可用资源 Available: ")
	for j := 0; j < len(s.Total); j++ {
		fmt.Printf(" %s=%d", s.Resources[j], s.Available[j])
	}
	fmt.Println()
	for _, p := range s.Processes {
		mark := ""
		if p.Finished {
			mark = " [已完成]"
		}
		fmt.Printf("%s  Max=%v  Allocation=%v  Need=%v%s\n",
			p.Name, p.Max, p.Allocation, p.Need, mark)
	}
}

// main 整体流程
func main() {
	resources, total, max, allocation := readInput()
	s := NewSystem(resources, total, max, allocation)

	for {
		s.PrintState()

		if s.AllFinished() {
			fmt.Println("\n系统中全部进程运行完毕！")
			return
		}

		var pid int
		fmt.Print("\n请输入发出请求的进程号（输入 0 退出）: ")
		fmt.Scan(&pid)
		if pid == 0 {
			fmt.Println("退出系统。")
			return
		}

		req := make([]int, len(s.Total))
		fmt.Printf("进程 P%d 请求各资源（%s）数目：\n", pid, strings.Join(s.Resources, "、"))
		for j := range req {
			fmt.Printf("  资源 %s: ", s.Resources[j])
			fmt.Scan(&req[j])
		}

		_, msg := s.RequestResource(pid, req)
		fmt.Println(msg)
	}
}
