package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Mbetull/goscanner/output"
	"github.com/Mbetull/goscanner/scanner"
)

func printHelp() {
	output.PrintBanner()
	fmt.Println("  Usage:")
	fmt.Println("    goscanner <target> [options]\n")
	fmt.Println("  Options:")
	fmt.Println("    -p <range>      Port range (default: 1-1024)")
	fmt.Println("                     Examples: -p 80, -p 1-65535, -p 22,80,443")
	fmt.Println("    -w <count>       Worker count (default: 500)")
	fmt.Println("    -t <duration>    Timeout duration (default: 1s)")
	fmt.Println("    -o <file>        JSON report file (e.g., -o report.json)")
	fmt.Println("    --help           Show this help message\n")
	fmt.Println("  Examples:")
	fmt.Println("    goscanner 192.168.1.1")
	fmt.Println("    goscanner scanme.nmap.org -p 1-9999")
	fmt.Println("    goscanner 10.0.0.1 -p 22,80,443")
	fmt.Println("    goscanner 10.0.0.1 -p 1-65535 -w 1000 -o report.json")
}

func parsePorts(input string) (int, int, []int, error) {
	if strings.Contains(input, ",") {
		var ports []int
		for _, p := range strings.Split(input, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil {
				return 0, 0, nil, fmt.Errorf("invalid port: %s", p)
			}
			ports = append(ports, n)
		}
		return 0, 0, ports, nil
	}

	if strings.Contains(input, "-") {
		parts := strings.Split(input, "-")
		start, err1 := strconv.Atoi(parts[0])
		end, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			return 0, 0, nil, fmt.Errorf("Invalid port range: %s", input)
		}
		return start, end, nil, nil
	}

	n, err := strconv.Atoi(input)
	if err != nil {
		return 0, 0, nil, fmt.Errorf("invalid port: %s", input)
	}
	return n, n, nil, nil
}

func main() {
	if len(os.Args) < 2 || os.Args[1] == "--help" || os.Args[1] == "-h" {
		printHelp()
		os.Exit(0)
	}

	host := os.Args[1]

	startPort := 1
	endPort := 1024
	var specificPorts []int
	workers := 500
	timeout := 1 * time.Second
	jsonOutput := ""

	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-p":
			if i+1 >= len(args) {
				fmt.Println("  [!] No value provided for -p")
				os.Exit(1)
			}
			i++
			s, e, specific, err := parsePorts(args[i])
			if err != nil {
				fmt.Printf("  [!] %s\n", err)
				os.Exit(1)
			}
			if specific != nil {
				specificPorts = specific
			} else {
				startPort = s
				endPort = e
			}
		case "-w":
			if i+1 >= len(args) {
				fmt.Println("  [!] No value provided for -w")
				os.Exit(1)
			}
			i++
			w, err := strconv.Atoi(args[i])
			if err != nil {
				fmt.Println("  [!] Invalid worker count")
				os.Exit(1)
			}
			workers = w
		case "-t":
			if i+1 >= len(args) {
				fmt.Println("  [!] No value provided for -t")
				os.Exit(1)
			}
			i++
			d, err := time.ParseDuration(args[i])
			if err != nil {
				fmt.Println("  [!] Invalid timeout (e.g., 500ms, 2s)")
				os.Exit(1)
			}
			timeout = d
		case "-o":
			if i+1 >= len(args) {
				fmt.Println("  [!] No value provided for -o")
				os.Exit(1)
			}
			i++
			jsonOutput = args[i]
		default:
			fmt.Printf("  [!] Unknown parameter: %s\n", args[i])
			printHelp()
			os.Exit(1)
		}
	}

	output.PrintBanner()

	var results []scanner.ScanResult

	if specificPorts != nil {
		output.PrintScanInfo(host, 0, 0, workers, timeout)
		fmt.Printf("  [*] Portlar      : %v\n\n", specificPorts)
		start := time.Now()
		target := scanner.ScanTarget{
			Host:        host,
			StartPort:   specificPorts[0],
			EndPort:     specificPorts[len(specificPorts)-1],
			Timeout:     timeout,
			WorkerCount: workers,
			OnlyPorts:   specificPorts,
		}
		results = scanner.Run(target)
		output.PrintResults(results)
		output.PrintSummary(len(results), time.Since(start))
	} else {
		output.PrintScanInfo(host, startPort, endPort, workers, timeout)
		start := time.Now()
		target := scanner.ScanTarget{
			Host:        host,
			StartPort:   startPort,
			EndPort:     endPort,
			Timeout:     timeout,
			WorkerCount: workers,
		}
		results = scanner.Run(target)
		output.PrintResults(results)
		output.PrintSummary(len(results), time.Since(start))
	}

	if jsonOutput != "" {
		if err := output.SaveJSON(host, results, jsonOutput); err != nil {
			fmt.Printf("  [!] JSON could not be saved: %s\n", err)
		}
	}
}
