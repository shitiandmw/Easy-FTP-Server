# 🚀 Easy FTP Server

[English](README.md) | [中文](README_ZH.md)

> 💙 **Proudly powered by DeepSeek-V4.1-Flash.**

> Tired of setting up FTP servers?
> 
> Frustrated with complex configurations?
> 
> Confused by command-line operations?
>
> Don't worry, Easy FTP Server is here! 🎉

## 😎 What is this?

This is a **super simple** FTP server!

- ✨ 3-second setup, one-click start
- 🎯 No complex commands to remember
- 🔒 Built-in user authentication, secure and reliable
- 🎨 Clean interface, foolproof operation
- 🔄 Support auto-start, worry-free
- 🌐 Listen on IPv4 only, IPv6 link-local (fe80) only, or both
- 📋 Copy-ready FTP addresses (IPv6 link-local URLs are shareable, without a server-local zone ID)
- 🖥️ Compact single-screen GUI (440×664) that auto-fits smaller displays

It's that simple! Choose a directory, set a password, click start, done! 🚀

## 💫 Interface Preview

![Interface Preview](assets/demo_en.png)

## ✨ What's new in this fork

- IPv4-only (`tcp4`), IPv6-only (`tcp6`), and dual-stack listening modes; each mode actually listens on its matching address family.
- Link-local IPv6 (`fe80::`) support, with local `goftp` fixes for IPv6 passive mode (EPSV) and listener address-family selection.
- Prefers a real LAN adapter (Ethernet/Wi-Fi) for the advertised address; VPN/TUN virtual adapters are not advertised.
- Compact one-screen GUI (440×664): justified Chinese labels, right-aligned English labels, 32px field spacing, centered/adaptive address rows, and automatic height fit on small displays.
- Existing `config.json` files remain compatible; a missing `ListenMode` defaults to IPv4.

## 🛠️ Open Source Credits

This project is built upon these excellent open source projects:

- [Wails](https://wails.io/) - The Go framework for building cross-platform desktop apps
- [React](https://react.dev/) - The library for web and native user interfaces
- [Tailwind CSS](https://tailwindcss.com/) - A utility-first CSS framework
- [goftp/server](https://github.com/goftp/server) - A FTP server implementation in Go
- [systray](https://github.com/getlantern/systray) - Cross-platform system tray implementation
- [go-ole](https://github.com/go-ole/go-ole) - Go bindings for Windows COM
- [vite](https://vitejs.dev/) - Next generation frontend tooling

Special thanks to these amazing projects that made this simple FTP server possible!

## 🎯 Requirements

- Windows 7+ (64-bit)
- For building: Go 1.22+, Node.js 18+, and Wails CLI v2.9.2

## 🗺️ Roadmap

- [x] Windows version release
- [ ] ⭐️ 100 stars - Mac version support
- [ ] More features coming with your suggestions!

## 🚀 Quick Start

### Download

You can download the latest pre-built binaries from the [Releases](https://github.com/shitiandmw/easy-ftp-server/releases) page.

| Platform | Architecture | Download |
|----------|-------------|----------|
| Windows | 64-bit | [EasyFTPServer-windows-amd64.zip](https://github.com/shitiandmw/easy-ftp-server/releases/latest/download/EasyFTPServer-windows-amd64.zip) |

### User Guide

1. Download the latest version
2. Double click to run
3. Set share directory and password
4. Click start
5. Perfect! 🎉

### Development Guide

#### Environment Setup

```bash
# Make sure you have installed
- Go 1.22+
- Node.js 18+
- npm
- Wails CLI v2.9.2 (go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.2)
```

#### Development Mode

```bash
# Install frontend dependencies
cd frontend
npm install

# Start development server
cd ..
wails dev
```

#### Build

```bash
# Generate release version
wails build -platform windows/amd64 -clean
```

## 🤝 Contributing

PRs are welcome! But before that, please ensure:
1. Your code is simple (we love simplicity!)
2. Your code is elegant (we love elegance too!)
3. You're in a good mood (this is the most important!)

## 📝 License

MIT - Use it freely, just give us a star! ⭐️

## 🤔 FAQ

Q: Why is this project so simple?
A: Because simplicity is beautiful!

Q: Will this project stay this simple?
A: Yes, we will continue to keep it simple!
