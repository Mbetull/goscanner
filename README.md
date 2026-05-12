# 🔍 GoScanner
A fast, concurrent, and flexible TCP port scanner written in Go.

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=flat)
![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20macOS-lightgrey?style=flat)

---

## ✨ Features

- ⚡ **High Performance:** Uses a goroutine worker pool for lightning-fast concurrent scanning.
- 🎯 **Advanced Port Parsing:** Supports ranges (`1-1000`), specific lists (`22,80,443`), or single ports.
- 🏷️ **Service Identification:** Automatically detects common service names (SSH, HTTP, MySQL, etc.).
- 📡 **Banner Grabbing:** Attempts to retrieve service banners for version detection and reconnaissance.
- 📄 **JSON Reports:** Export scan results to a structured JSON file for further analysis.
- 🎨 **Modern CLI:** Colorful and intuitive terminal interface with clear progress information.

---

## 📦 Installation

### 1. Installation via Go (Recommended)
If you have Go installed, you can install the binary directly to your system path. This allows you to run `goscanner` from any directory:

```bash
git clone [https://github.com/Mbetull/goscanner.git](https://github.com/Mbetull/goscanner.git)
cd goscanner
go install .

---

## 🚀 Usage

GoScanner is designed to be as simple as industry-standard tools like Nmap.

```bash
# Basic scan (default ports 1-1024)
goscanner 192.168.1.1

# Scan a specific port range
goscanner scanme.nmap.org -p 1-9000

# Scan specific ports only
goscanner 10.0.0.1 -p 22,80,443,3389

# Fast scan with custom workers and JSON output
goscanner 10.0.0.5 -p 1-65535 -w 1000 -o report.json

# Display help menu
goscanner --help

---

## ⚙️ Options

| Flag | Description | Default |
|:---:|---|:---:|
| `<host>` | Target IP address or domain **(Required)** | — |
| `-p` | Port range (e.g., `80`, `1-1024`, `22,443`) | `1-1024` |
| `-w` | Number of concurrent workers | `500` |
| `-t` | Connection timeout (e.g., `500ms`, `2s`) | `1s` |
| `-o` | Save results to a JSON file | — |
| `--help` | Show usage information | — |

---

## 📋 Example Output

```text
  🔍 GoScanner — TCP Port Scanner by Mbetull
  ----------------------------------------
  [*] Hedef        : scanme.nmap.org
  [*] Port Aralığı : 1 - 1024
  [*] Worker       : 500
  [*] Timeout      : 1s

  [+] Port 22     AÇIK   SSH              Banner: SSH-2.0-OpenSSH_6.6.1p1 Ubuntu
  [+] Port 80     AÇIK   HTTP

  ----------------------------------------
  [*] Tarama tamamlandı : 3.005s
  [*] Toplam açık port  : 2

  ---

## 🛡️ Disclaimer
This tool is developed for **educational purposes** and **authorized security testing** only. The author is not responsible for any misuse or damage caused by this program. Always obtain permission before scanning any target.

---

## 📝 License
Distributed under the MIT License. See [LICENSE](LICENSE) for more information.

**Developed with ❤️ by [Meryem Betül](https://github.com/Mbetull)**