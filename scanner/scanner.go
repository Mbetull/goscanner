package scanner

import (
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

type ScanResult struct {
	Port   int
	Open   bool
	Banner string
}

type ScanTarget struct {
	Host        string
	StartPort   int
	EndPort     int
	Timeout     time.Duration
	WorkerCount int
	OnlyPorts   []int
}

func scanPort(host string, port int, timeout time.Duration) ScanResult {
	address := fmt.Sprintf("%s:%d", host, port)

	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return ScanResult{Port: port, Open: false}
	}
	defer conn.Close()

	banner := grabBanner(conn, timeout)
	return ScanResult{Port: port, Open: true, Banner: banner}
}

func Run(target ScanTarget) []ScanResult {
	var ports []int
	if target.OnlyPorts != nil {
		ports = target.OnlyPorts
	} else {
		for p := target.StartPort; p <= target.EndPort; p++ {
			ports = append(ports, p)
		}
	}

	jobs := make(chan int, len(ports))
	results := make(chan ScanResult, len(ports))

	var wg sync.WaitGroup

	for i := 0; i < target.WorkerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for port := range jobs {
				results <- scanPort(target.Host, port, target.Timeout)
			}
		}()
	}

	for _, port := range ports {
		jobs <- port
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	var openPorts []ScanResult
	for result := range results {
		if result.Open {
			openPorts = append(openPorts, result)
		}
	}

	sort.Slice(openPorts, func(i, j int) bool {
		return openPorts[i].Port < openPorts[j].Port
	})

	return openPorts
}
