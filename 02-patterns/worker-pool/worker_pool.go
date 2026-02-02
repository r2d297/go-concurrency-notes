package main

import (
	"fmt"
	"sync"
	"time"
)

type Job struct {
	ID   int
	Data interface{}
}

type Result struct {
	JobID int
	Value interface{}
	Err   error
}

// Example1_BasicWorkerPool 基本的 worker pool
func Example1_BasicWorkerPool() {
	fmt.Println("=== Example 1: Basic Worker Pool ===")

	const numWorkers = 3
	const numJobs = 10

	jobs := make(chan Job, numJobs)
	results := make(chan Result, numJobs)

	// 启动 workers
	var wg sync.WaitGroup
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range jobs {
				fmt.Printf("Worker %d processing job %d\n", id, job.ID)
				time.Sleep(100 * time.Millisecond)
				results <- Result{JobID: job.ID, Value: job.ID * 2}
			}
		}(w)
	}

	// 发送任务
	for j := 0; j < numJobs; j++ {
		jobs <- Job{ID: j}
	}
	close(jobs)

	// 等待完成
	go func() {
		wg.Wait()
		close(results)
	}()

	// 收集结果
	for result := range results {
		fmt.Printf("Result: Job %d = %v\n", result.JobID, result.Value)
	}
}

func main() {
	Example1_BasicWorkerPool()
}
