// 核心银行家算法执行逻辑
package main

import "fmt"

// RequestResource 处理进程 pid（从 1 开始）的资源请求 req
// 返回 ok 是否成功分配，msg 为结果说明
func (s *System) RequestResource(pid int, req []int) (bool, string) {
	if pid < 1 || pid > len(s.Processes) {
		return false, "进程号不合法"
	}

	idx := pid - 1
	p := s.Processes[idx]
	if p.Finished {
		return false, fmt.Sprintf("进程 P%d 已运行完毕，无法再申请", pid)
	}

	// 判断一：请求量不能超过该进程还需的 Need
	for i := 0; i < len(req); i++ {
		if req[i] > p.Need[i] {
			return false, fmt.Sprintf("请求量 %d 超过进程 P%d 还需 %d", req[i], pid, p.Need[i])
		}
	}

	// 判断二：请求量不能超过当前可用 Available
	for i := 0; i < len(req); i++ {
		if req[i] > s.Available[i] {
			return false, fmt.Sprintf("请求量 %d 超过当前可用 %d", req[i], s.Available[i])
		}
	}

	// 试探分配
	s.doTrial(idx, req)

	// 安全性检查
	safe, _ := s.isSafe()
	if !safe {
		s.undoTrial(idx, req) // 不安全则回滚
		return false, "若满足该申请，系统将进入不安全状态，可能导致死锁"
	}

	// 分配成功；若该进程已拿满，则运行完毕并释放资源
	if s.isDone(idx) {
		s.release(idx)
		return true, fmt.Sprintf("分配成功，进程 P%d 所需资源已满足，运行完毕并释放资源", pid)
	}
	return true, "分配成功，系统处于安全状态"

}

// doTrial 试探分配：Available 扣、Allocation 加、Need 减
func (s *System) doTrial(idx int, req []int) {
	p := s.Processes[idx]
	for j := range req {
		s.Available[j] -= req[j]
		p.Allocation[j] += req[j]
		p.Need[j] -= req[j]
	}
}

// undoTrial 回滚试探分配：与 doTrial 完全相反
func (s *System) undoTrial(idx int, req []int) {
	p := s.Processes[idx]
	for j := range req {
		s.Available[j] += req[j]
		p.Allocation[j] -= req[j]
		p.Need[j] += req[j]
	}
}

// isSafe 安全性检查：返回系统是否安全，以及一条安全序列
func (s *System) isSafe() (bool, []string) {
	n, m := len(s.Processes), len(s.Total)

	finish := make([]bool, n)
	work := make([]int, m)
	copy(work, s.Available) // Work 初始 = 当前 Available

	seq := make([]string, 0, n)

	for {
		//这个是来记录每一轮是否有一个进程可以完成，若一个都没有就退出
		found := false
		for i := 0; i < n; i++ {
			if finish[i] {
				continue
			}

			p := s.Processes[i]
			if p.Finished { // 已完成的进程直接视为安全
				finish[i] = true
				seq = append(seq, p.Name)
				found = true
				continue
			}

			// 判断 work 能否覆盖该进程剩余的 Need
			enough := true
			for j := 0; j < m; j++ {
				if p.Need[j] > work[j] {
					enough = false
					break
				}
			}
			if enough {
				for j := 0; j < m; j++ { // 进程可完成，回收它的 Allocation
					work[j] += p.Allocation[j]
				}
				finish[i] = true
				seq = append(seq, p.Name)
				found = true
			}
		}

		if !found { // 一整轮没有任何新进程能完成，卡住了，退出
			break
		}
	}

	for _, f := range finish {
		if !f {
			return false, nil // 有进程永远完不成 -> 不安全
		}
	}
	return true, seq
}

// isDone 判断进程是否已拿满所需资源（Need 全为 0）
func (s *System) isDone(idx int) bool {
	for _, v := range s.Processes[idx].Need {
		if v != 0 {
			return false
		}
	}
	return true
}

// release 释放进程占有的全部资源，并标记完成
func (s *System) release(idx int) {
	p := s.Processes[idx]
	for j := 0; j < len(s.Total); j++ {
		s.Available[j] += p.Allocation[j] // 回收
		p.Allocation[j] = 0
	}
	p.Finished = true
}

// AllFinished 判断所有进程是否都已完成
func (s *System) AllFinished() bool {
	for _, p := range s.Processes {
		if !p.Finished {
			return false
		}
	}
	return true
}
