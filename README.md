# GoScanner

> A fast, concurrent, and flexible TCP port scanner written in Go.

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=flat)
![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20macOS-lightgrey?style=flat)

---

##  Overview

**GoScanner** is a high-performance TCP port scanner built with Go, designed for speed, simplicity, and flexibility.  
It uses concurrent goroutines with a worker pool architecture to efficiently scan targets while keeping resource usage optimized.

Inspired by the usability of tools like Nmap, GoScanner provides:

- Fast concurrent scanning
- Flexible port parsing
- Service detection
- Banner grabbing
- JSON report exporting
- Clean and modern CLI output

---

##  Features

-  **High Performance**  
  Uses a goroutine-based worker pool for extremely fast concurrent scanning.

-  **Flexible Port Parsing**  
  Supports:
  - Single ports → `80`
  - Port ranges → `1-1000`
  - Multiple ports → `22,80,443`

-  **Service Detection**  
  Identifies common services such as:
  - SSH
  - HTTP/HTTPS
  - FTP
  - MySQL
  - RDP
  - And more...

-  **Banner Grabbing**  
  Attempts to retrieve banners from open services for basic version detection and reconnaissance.

-  **JSON Report Export**  
  Save scan results in structured JSON format for automation or reporting.

-  **Modern CLI Experience**  
  Clean, colorful, and user-friendly terminal output.

---

#  Installation

## 1️⃣ Install via Go (Recommended)

If Go is installed on your system:

```bash
git clone https://github.com/Mbetull/goscanner.git
cd goscanner
go install .
```

After installation, you can run:

```bash
goscanner
```

from anywhere in your terminal.

---

## 2️⃣ Manual Build

You can also build the binary manually:

```bash
git clone https://github.com/Mbetull/goscanner.git
cd goscanner
go build -o goscanner .
```

Run it:

### Linux/macOS

```bash
./goscanner
```

### Windows

```powershell
goscanner.exe
```

---

#  Usage

## Basic Scan

Scans default ports `1-1024`:

```bash
goscanner 192.168.1.1
```



## Scan a Port Range

```bash
goscanner scanme.nmap.org -p 1-9000
```



## Scan Specific Ports

```bash
goscanner 10.0.0.1 -p 22,80,443,3389
```



## High-Speed Full Port Scan

```bash
goscanner 10.0.0.5 -p 1-65535 -w 1000
```


## Save Results as JSON

```bash
goscanner 10.0.0.5 -p 1-65535 -o report.json
```



## Custom Timeout

```bash
goscanner 192.168.1.10 -t 2s
```



## Help Menu

```bash
goscanner --help
```

---

# ⚙️ Command Line Options

| Flag | Description | Default |
|------|-------------|----------|
| `<host>` | Target IP address or domain | Required |
| `-p` | Port range (`80`, `1-1024`, `22,443`) | `1-1024` |
| `-w` | Number of concurrent workers | `500` |
| `-t` | Connection timeout | `1s` |
| `-o` | Save results to JSON file | Disabled |
| `--help` | Show help menu | — |

---

# 📋 Example Output

```plaintext
 GoScanner — TCP Port Scanner by Mbetull
------------------------------------------

[*] Target       : scanme.nmap.org
[*] Port Range   : 1 - 1024
[*] Workers      : 500
[*] Timeout      : 1s

[+] Port 22     OPEN   SSH
    Banner: SSH-2.0-OpenSSH_6.6.1p1 Ubuntu

[+] Port 80     OPEN   HTTP

------------------------------------------
[*] Scan completed in : 3.005s
[*] Total open ports  : 2
```

---

#  Architecture

GoScanner is designed around Go’s concurrency model:

- Goroutine worker pools
- Channel-based task distribution
- Efficient timeout handling
- Lightweight TCP connection probing

This architecture enables high-speed scanning while maintaining scalability and low memory usage.

---

# 📁 JSON Report Example

```json
[
  {
    "port": 22,
    "service": "SSH",
    "status": "open",
    "banner": "SSH-2.0-OpenSSH_6.6.1p1 Ubuntu"
  },
  {
    "port": 80,
    "service": "HTTP",
    "status": "open",
    "banner": ""
  }
]
```

---

# 🛡️ Disclaimer

This tool is intended **strictly for educational purposes and authorized security testing only**.

The author is **not responsible** for any misuse, illegal activity, or damage caused by this software.

Always ensure you have proper authorization before scanning any target.

---

# 📝 License

Distributed under the **MIT License**.  
See the `LICENSE` file for more information.

---

# 👩‍💻 Author

Developed with by **Meryem Betül**

