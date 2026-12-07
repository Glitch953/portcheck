package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// parsePorts takes things like "80", "20-25" or "22,80,443-445"
func parsePorts(s string) ([]int, error) {
	var out []int
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "-") {
			bits := strings.SplitN(part, "-", 2)
			a, err1 := strconv.Atoi(bits[0])
			b, err2 := strconv.Atoi(bits[1])
			if err1 != nil || err2 != nil || a > b || a < 1 || b > 65535 {
				return nil, fmt.Errorf("bad range: %s", part)
			}
			for i := a; i <= b; i++ {
				out = append(out, i)
			}
		} else {
			n, err := strconv.Atoi(part)
			if err != nil || n < 1 || n > 65535 {
				return nil, fmt.Errorf("bad port: %s", part)
			}
			out = append(out, n)
		}
	}
	return out, nil
}

func main() {
	host := flag.String("host", "", "host or IP to check")
	ports := flag.String("p", "1-1024", "ports, e.g. 80 or 1-1000 or 22,80,443")
	timeout := flag.Int("t", 800, "timeout per port in ms")
	workers := flag.Int("w", 100, "how many checks to run at once")
	flag.Parse()

	if *host == "" {
		fmt.Println("usage: portcheck -host <host> [-p 1-1024] [-t 800] [-w 100]")
		os.Exit(1)
	}

	list, err := parsePorts(*ports)
	if err != nil || len(list) == 0 {
		fmt.Println("couldn't read the port list:", err)
		os.Exit(1)
	}

	jobs := make(chan int)
	var mu sync.Mutex
	var open []int
	var wg sync.WaitGroup

	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range jobs {
				addr := net.JoinHostPort(*host, strconv.Itoa(p))
				c, err := net.DialTimeout("tcp", addr, time.Duration(*timeout)*time.Millisecond)
				if err == nil {
					c.Close()
					mu.Lock()
					open = append(open, p)
					mu.Unlock()
				}
			}
		}()
	}

	start := time.Now()
	for _, p := range list {
		jobs <- p
	}
	close(jobs)
	wg.Wait()

	sort.Ints(open)
	if len(open) == 0 {
		fmt.Println("no open ports found")
	}
	for _, p := range open {
		fmt.Printf("%d/tcp open\n", p)
	}
	fmt.Printf("\nchecked %d ports in %.1fs\n", len(list), time.Since(start).Seconds())
}
