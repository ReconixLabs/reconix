package engine

import "sync"

// RunWorkers executes all jobs using a bounded pool of maxWorkers goroutines.
// A deferred recover inside each worker prevents a panicking job from hanging
// the WaitGroup forever.
func RunWorkers(jobs []func(), maxWorkers int) {

	if len(jobs) == 0 {
		return
	}

	if maxWorkers <= 0 {
		maxWorkers = 20
	}

	jobChan := make(chan func())

	var wg sync.WaitGroup

	for i := 0; i < maxWorkers; i++ {

		go func() {
			for job := range jobChan {
				func() {
					defer wg.Done()
					defer func() {
						if r := recover(); r != nil {
							// absorb the panic so the WaitGroup counter is always decremented
						}
					}()
					job()
				}()
			}
		}()
	}

	for _, job := range jobs {
		wg.Add(1)
		jobChan <- job
	}

	close(jobChan)

	wg.Wait()
}
