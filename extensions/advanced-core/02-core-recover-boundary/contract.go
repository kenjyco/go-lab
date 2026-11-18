package corecontract

import "sync"

type recoverResult struct {
	events []string
	inner  any
	outer  any
}

func indirect() any {
	return recover()
}

func recoverBoundary() recoverResult {
	var result recoverResult
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			result.outer = recover()
			if result.outer == "probe" {
				result.events = append(result.events, "outer:probe")
			} else {
				result.events = append(result.events, "outer:nil")
			}
		}()
		defer func() {
			var inner any
			inner = recover()
			result.inner = inner
			if inner == "probe" {
				result.events = append(result.events, "inner:probe")
			} else {
				result.events = append(result.events, "inner:nil")
			}
		}()

		result.events = append(result.events, "worker:panic")
		panic("probe")
		result.events = append(result.events, "worker:after")
	}()
	wg.Wait()
	result.events = append(result.events, "joined")
	return result
}
