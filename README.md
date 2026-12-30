# 🔓 403 Bypass

### HTTP Security Testing & Web Reconnaissance Framework

**403 Bypass** is a Go-based HTTP security testing and web reconnaissance tool designed to help security professionals evaluate HTTP access-control behavior, reverse-proxy configurations, and request-handling differences.

Cross-platform CLI support for **Windows, Linux, and macOS**, with a web interface designed for iPhone/mobile use.

<p align="center">

  **Developed by [Ethical Hacker India](https://github.com/Ethical-Hacker-India)**

</p>

---

## ✨ Features

### 🔍 HTTP Testing Modules

The project includes 22 HTTP testing categories:

| # | Module |
|---|---|
| 01 | HTTP Verbs |
| 02 | Path Case |
| 03 | Headers |
| 04 | End Paths |
| 05 | Middle Paths |
| 06 | Double Encoding |
| 07 | Unicode |
| 08 | HTTP Versions |
| 09 | HTTP Parser |
| 10 | Hop-by-Hop Headers |
| 11 | Absolute URI |
| 12 | Method Override |
| 13 | Path Normalization |
| 14 | Suffix Tricks |
| 15 | Header Confusion |
| 16 | Host Override |
| 17 | Forwarded Trust |
| 18 | Protocol Confusion |
| 19 | IP Encoding |
| 20 | Raw Duplicates |
| 21 | Raw Authority |
| 22 | Raw Desync |

### ⚙️ Additional Capabilities

- Custom HTTP headers
- HTTP method override testing
- Proxy support
- Forwarded-IP header testing
- Rate-limit detection
- Retry handling with backoff
- JSON and JSONL output
- Output file support
- Mobile-friendly web interface

### 💻 Platform Support

| Platform | Support |
|---|---|
| Windows | CLI |
| Linux | CLI |
| macOS | CLI |
| iPhone | Web UI |

---

## 📦 Requirements

- Go version **1.26.0 or later**
- Internet connection for installation and dependency retrieval
- Permission to test the target application

Check your Go installation:

```bash
go version
```

---

## 🚀 Installation

Install using the module path declared in `go.mod`:

```bash
go install github.com/Ethical-Hacker-India/403bypass@latest
```

Alternatively, build from source:

```bash
git clone https://github.com/Ethical-Hacker-India/403-Bypass.git
```

```bash
cd 403-Bypass
```

```bash
go build -o 403bypass .
```

For Windows:

```powershell
go build -o 403bypass.exe .
```

---

## 🧭 Getting Started

Display the available command-line options:

```bash
./403bypass --help
```

Windows:

```powershell
.\403bypass.exe --help
```

Refer to the built-in help output for the supported commands, flags, and configuration options in your installed version.

---

## 📊 Output

The project supports:

- JSON output
- JSONL output
- Output file storage

These formats can help organize test observations and support further analysis.

---

## 🛡️ Responsible Use

This project is intended for:

- Authorized penetration testing
- Security research in controlled environments
- Testing applications you own or administer
- Defensive validation of reverse proxies and HTTP access controls
- Educational HTTP protocol research

**Important:** Only test systems for which you have explicit authorization. Do not use this software to access restricted resources, evade security controls, disrupt services, or violate applicable laws.

The author is not responsible for misuse or unauthorized activity.

---

## 🤝 Contributing

Contributions, bug reports, and suggestions are welcome.

1. Fork the repository.
2. Create a feature branch.
3. Make your changes.
4. Test your changes.
5. Submit a pull request.

Please include clear descriptions and reproducible details when reporting bugs.

---

## 📄 License

This project is distributed under the **MIT License**.

See [`LICENSE`](LICENSE) for details.

---

## 👨‍💻 Developer

**Ethical Hacker India**

GitHub: https://github.com/Ethical-Hacker-India

Repository: https://github.com/Ethical-Hacker-India/403-Bypass

---

<p align="center">

  **Built for security research. Designed for responsible testing.**

  ⭐ If you find this project useful, consider starring the repository.

</p>
