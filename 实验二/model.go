package main

import "fmt"

// Process 表示一个并发进程
// 一个进程有三个 m 长的切片：Max、Allocation、Need，三者下标 j 一一对应同一种资源
type Process struct {
	Name       string // 进程名，如 P1、P2
	Max        []int  // 最大需求：该进程运行全程最多需要各资源多少个
	Allocation []int  // 已分配：系统目前已发给该进程的各资源量
	Need       []int  // 还需：Max - Allocation，算出来
	Finished   bool   // 是否已运行完毕并释放资源
}

// System 表示整个银行模拟系统
type System struct {
	Resources []string   // 资源名列表，长度 m，如 ["A","B","C"]
	Total     []int      // 每种资源的总量，长度 m，固定不变
	Available []int      // 当前可用资源，长度 m，随分配/回收动态变化
	Processes []*Process // 进程列表，长度 n
}

// NewSystem 从键盘读入 n、m 及各矩阵，构造并返回一个系统指针
func NewSystem(resources []string, total []int, max, allocation [][]int) *System {
	n, m := len(max), len(total)

	s := &System{
		Resources: resources,
		Total:     total,
		Available: make([]int, m),
		Processes: make([]*Process, n),
	}

	sumAllocated := make([]int, m) // 临时累加：每种资源已被分配的总量

	for i := 0; i < n; i++ {
		p := &Process{
			Name:       fmt.Sprintf("P%d", i+1),
			Max:        max[i],                               // 只读，直接引用
			Allocation: append([]int(nil), allocation[i]...), // 会被改，拷贝一份
			Need:       make([]int, m),
		}

		for j := 0; j < m; j++ {
			p.Need[j] = p.Max[j] - p.Allocation[j]
			sumAllocated[j] += p.Allocation[j]
		}
		s.Processes[i] = p
	}

	// Available = Total - 已分配总和
	for j := 0; j < m; j++ {
		s.Available[j] = total[j] - sumAllocated[j]
	}

	return s
}
