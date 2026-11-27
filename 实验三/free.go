// 释放分区、合并相邻空闲区 Free()
package main

import "fmt"

func (m *MemoryManager) Free(job string) error {
	part, exists := m.Allocated[job] //part 是这个 job 的开始位置和 size，exists 是 job 是否存在
	if !exists {
		return fmt.Errorf("作业 %s 没有可释放的分区", job)
	}

	var prev *FreeNode
	next := m.FreeHead
	for next != nil && next.Start < part.Start {
		prev = next
		next = next.Next
	}

	node := &FreeNode{Partition: part, Next: next}
	if prev == nil {
		m.FreeHead = node
	} else {
		prev.Next = node
	}

	delete(m.Allocated, job)

	//检查左侧，上一个空闲节点末尾地址和当前已释放的节点的起始地址重合，就合并
	if prev != nil && prev.End() == node.Start {
		prev.Size += node.Size
		prev.Next = node.Next
		node = prev
	}

	// 检查右侧。node 可能已经包含左侧空闲区。
	if node.Next != nil && node.End() == node.Next.Start {
		node.Size += node.Next.Size
		node.Next = node.Next.Next
	}

	return nil
}
