package main

import (
	"context"
	"fmt"
	"time"
)

type Context interface {
	Deadline() (deadline time.Time, ok bool)
	Done() <-chan struct{}
	Err() error
	Value(key interface{}) interface{}
}

func func1(ctx context.Context, name string) {
	select {
	case <-ctx.Done():
		fmt.Printf("%s, 超时了, 准备退出...\n", name)
		fmt.Println("ctx.Err", ctx.Err().Error())
	case <-time.After(3 * time.Second):
		fmt.Printf("%s, 数据库查询完成\n", name)
	}
}

func func2(ctx context.Context) {
	fmt.Printf("ctx.Value(\"name\").(string): %v\n", ctx.Value("name").(string))
}

func main() {
	/* ---------- 根context ---------- */
	parent := context.Background()

	deadTime, ok := parent.Deadline()
	fmt.Println("超时时间和是否设置超时", deadTime, ok)

	// 死锁, 因为context.Background()是无超时
	// <-ctx.Done()

	fmt.Printf("ctx.Err(): %v\n", parent.Err())

	/* ---------- context派生 ---------- */
	ctx1, cancel := context.WithCancel(parent)
	go func1(ctx1, "cancel")
	time.Sleep(2 * time.Second)
	cancel() // 子goroutine 2s之后超时退出

	ctx2, cancel2 := context.WithDeadline(parent, time.Now().Add(1*time.Second))
	go func1(ctx2, "deadline") // 子goroutine 1s之后超时退出
	defer cancel2()

	ctx3, cancel3 := context.WithTimeout(parent, 500*time.Millisecond)
	go func1(ctx3, "timeout") // 子goroutine 0.5s之后超时退出
	defer cancel3()

	ctx4 := context.WithValue(parent, "name", "codepzj")
	go func2(ctx4)

	time.Sleep(5 * time.Second)
}
