// 分区数据结构、内存初始化、内存状态显示
package main

import (
	"fmt"
	"sort"
)

type Partition struct {
	Start int
	Size  int
}

// END 返回区间的右端点， 右端点不包含在分区内
func (p *Partition) End() int {
	return p.Start + p.Size
}

type FreeNode struct {
	Partition
	Next *FreeNode
}

type MemoryManager struct {
	FreeHead  *FreeNode
	Allocated map[string]Partition // 作业名 → 已分配分区
}

func NewMemoryManager(capacity int) *MemoryManager {
	return &MemoryManager{
		FreeHead: &FreeNode{
			Partition: Partition{Start: 0, Size: capacity},
		},
		Allocated: make(map[string]Partition),
	}
}

func (m *MemoryManager) Show() {
	type entry struct {
		Partition
		Label string
	}

	var layout []entry
	for node := m.FreeHead; node != nil; node = node.Next {
		layout = append(layout, entry{node.Partition, "空闲"})
	}
	for job, part := range m.Allocated {
		layout = append(layout, entry{part, "作业 " + job})
	}
	sort.Slice(layout, func(i, j int) bool {
		return layout[i].Start < layout[j].Start
	})

	fmt.Println("内存分布：")
	for _, part := range layout {
		fmt.Printf("  [%d, %d)  大小=%d  %s\n",
			part.Start, part.End(), part.Size, part.Label)
	}

	fmt.Print("空闲分区链：")
	if m.FreeHead == nil {
		fmt.Println("空")
		return
	}
	for node := m.FreeHead; node != nil; node = node.Next {
		fmt.Printf("[%d, %d)", node.Start, node.End())
		if node.Next != nil {
			fmt.Print(" -> ")
		}
	}
	fmt.Println()
}
