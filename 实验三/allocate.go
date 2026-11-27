// 首次适应分配算法 Allocate()
package main

import "fmt"

func (m *MemoryManager) Allocate(job string, size int) error {
	if job == "" || size <= 0 {
		return fmt.Errorf("作业名不能为空，申请大小必须大于 0")
	}

	if _, exists := m.Allocated[job]; exists {
		return fmt.Errorf("作业 %s 已占用一个分区", job)
	}

	var prev *FreeNode
	for current := m.FreeHead; current != nil; current = current.Next {
		if current.Size < size {
			prev = current
			continue
		}

		// 找到第一块够大的空闲区，从低地址端分配。
		m.Allocated[job] = Partition{Start: current.Start, Size: size}

		if current.Size == size {
			if prev == nil {
				m.FreeHead = current.Next
			} else {
				prev.Next = current.Next
			}
		} else {
			current.Start += size
			current.Size -= size
		}
		return nil
	}

	return fmt.Errorf("没有大小至少为 %d 的连续空闲分区", size)
}
