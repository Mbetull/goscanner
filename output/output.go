package output

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/Mbetull/goscanner/scanner"
	"github.com/fatih/color"
)

type ReportData struct {
	Host      string     `json:"host"`
	ScanTime  string     `json:"scan_time"`
	OpenPorts []PortInfo `json:"open_ports"`
	Total     int        `json:"total_open"`
}

type PortInfo struct {
	Port    int    `json:"port"`
	Service string `json:"service"`
	Banner  string `json:"banner,omitempty"`
}

func PrintBanner() {
	redBold := color.New(color.FgHiRed, color.Bold)
	redBold.Println(`
  ██████╗  ██████╗ ███████╗ ██████╗ █████╗ ███╗   ██╗
 ██╔════╝ ██╔═══██╗██╔════╝██╔════╝██╔══██╗████╗  ██║
 ██║  ███╗██║   ██║███████╗██║     ███████║██╔██╗ ██║
 ██║   ██║██║   ██║╚════██║██║     ██╔══██║██║╚██╗██║
 ╚██████╔╝╚██████╔╝███████║╚██████╗██║  ██║██║ ╚████║
  ╚═════╝  ╚═════╝ ╚══════╝ ╚═════╝╚═╝  ╚═╝╚═╝  ╚═══╝`)

	color.HiWhite("   GoScanner — TCP Port Scanner by Mbetull")
	color.HiBlack("  ------------------------------------------")
}

func PrintScanInfo(host string, startPort, endPort, workers int, timeout time.Duration) {
	fmt.Println()
	fmt.Printf("  ")
	color.Set(color.FgWhite)
	fmt.Print("[*] Target       : ")
	color.Set(color.FgHiRed)
	fmt.Println(host)

	if startPort != 0 && endPort != 0 {
		color.Unset()
		fmt.Printf("  ")
		color.Set(color.FgWhite)
		fmt.Print("[*] Port Range   : ")
		color.Set(color.FgHiRed)
		fmt.Printf("%d - %d\n", startPort, endPort)
	}

	color.Unset()
	fmt.Printf("  ")
	color.Set(color.FgWhite)
	fmt.Print("[*] Workers      : ")
	color.Set(color.FgHiRed)
	fmt.Println(workers)

	color.Unset()
	fmt.Printf("  ")
	color.Set(color.FgWhite)
	fmt.Print("[*] Timeout      : ")
	color.Set(color.FgHiRed)
	fmt.Println(timeout)
	color.Unset()
	fmt.Println()
}

func PrintResults(results []scanner.ScanResult) {
	green := color.New(color.FgHiGreen, color.Bold)

	if len(results) == 0 {
		color.HiRed("  [-] No open ports found.")
		return
	}

	for _, result := range results {
		serviceName := scanner.GetServiceName(result.Port)
		if result.Banner != "" {
			green.Printf("  [+] Port %-6d Open   %-15s  Banner: %s\n",
				result.Port, serviceName, result.Banner)
		} else {
			green.Printf("  [+] Port %-6d Open   %s\n",
				result.Port, serviceName)
		}
	}
}

func PrintSummary(total int, duration time.Duration) {
	fmt.Println()
	color.HiBlack("  ------------------------------------------")

	fmt.Printf("  ")
	color.Set(color.FgWhite)
	fmt.Print("[*] Scan completed in : ")
	color.Set(color.FgHiRed)
	fmt.Println(duration.Round(time.Millisecond))

	color.Unset()
	fmt.Printf("  ")
	color.Set(color.FgWhite)
	fmt.Print("[*] Total open ports  : ")
	color.Set(color.FgHiGreen)
	fmt.Println(total)
	color.Unset()
}

func SaveJSON(host string, results []scanner.ScanResult, filename string) error {
	var ports []PortInfo
	for _, r := range results {
		ports = append(ports, PortInfo{
			Port:    r.Port,
			Service: scanner.GetServiceName(r.Port),
			Banner:  r.Banner,
		})
	}

	report := ReportData{
		Host:      host,
		ScanTime:  time.Now().Format("2006-01-02 15:04:05"),
		OpenPorts: ports,
		Total:     len(ports),
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return err
	}

	color.HiBlack("\n  [*] Report saved: %s", filename)
	return nil
}
