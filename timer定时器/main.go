package main

import (
	"fmt"
	"time"
)

func TestAfterFunc() {
	t := time.AfterFunc(1*time.Second, func() {
		fmt.Println("time.AfterFunc在1秒后被触发了")
	})

	fmt.Println("<-t.C", <-t.C)
}

func TestAfter() {
	ch := time.After(1 * time.Second)
	fmt.Println("<ch", <-ch)
}

func TestTicker(sem <-chan struct{}) {
	t := time.NewTicker(1 * time.Second)
	defer t.Stop()

	for {
		select {
		case <-t.C:
			fmt.Println("轮询")
		case <-sem:
			fmt.Println("结束Ticker")
			return
		}
	}
}

func main() {
	t := time.NewTimer(2 * time.Second)
	res := t.Stop()
	fmt.Println("是否处于计时状态", res)

	// 因为停止计时了，重置一下计时时间
	t.Reset(1 * time.Second)
	fmt.Println("<-t.C", <-t.C)

	fmt.Println("1s结束了")

	res = t.Stop()
	fmt.Println("是否处于计时状态", res)

	go TestAfterFunc() // 测试TestAfterFunc
	go TestAfter()     // 测试TestAfter

	// 创建一个退出信号，要退出时往里面写值
	sem := make(chan struct{}, 1)
	go TestTicker(sem)
	// 5s后退出轮询
	time.AfterFunc(5*time.Second, func() {
		sem <- struct{}{}
	})
	for {
	}
}
