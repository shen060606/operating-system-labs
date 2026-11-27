// 初始化内存、读取用户操作、调用分配和回收函数
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("请输入初始内存容量：")
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Println("读取失败：", err)
		}
		return
	}

	capacity, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil || capacity <= 0 {
		fmt.Println("初始容量必须是正整数。")
		return
	}

	memory := NewMemoryManager(capacity)
	fmt.Println("命令格式：alloc 作业名 大小 / free 作业名 / show / exit")
	memory.Show()

	for {
		fmt.Print("\n请输入命令：")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("读取失败：", err)
			}
			return
		}

		//fields 按空白拆分一行,例如输入 alloc A 200，得到：
		//fields[0]	"alloc"	要执行的命令;
		// fields[1]	"A"	作业名;
		// fields[2]	"200"	申请大小，此时还是字符串

		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}

		switch fields[0] { //读取命令
		case "alloc":
			if len(fields) != 3 {
				fmt.Println("用法：alloc 作业名 大小")
				continue
			}
			size, err := strconv.Atoi(fields[2])
			if err != nil {
				fmt.Println("申请大小必须是整数。")
				continue
			}
			if err := memory.Allocate(fields[1], size); err != nil {
				fmt.Println("分配失败：", err)
			} else {
				fmt.Println("分配成功。")
			}
			memory.Show()

		case "free":
			if len(fields) != 2 {
				fmt.Println("用法：free 作业名")
				continue
			}
			if err := memory.Free(fields[1]); err != nil {
				fmt.Println("回收失败：", err)
			} else {
				fmt.Println("回收成功。")
			}
			memory.Show()

		case "show":
			memory.Show()

		case "exit":
			return

		default:
			fmt.Println("未知命令。可用命令是 alloc、free、show、exit。")

		}
	}
}
