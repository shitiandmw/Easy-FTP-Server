# 本地补丁说明

这里是为支持 IPv6 监听而做的最小修补版 `github.com/goftp/server`
（上游版本 `v0.0.0-20200708154336-f64f7c2d8a42`）。

通过 `go.mod` 中的

```
replace github.com/goftp/server => ./third_party/goftp
```

生效。只改了三处：

1. `conn.go` — `passiveListenIP()`

   上游把结果当作 `ip` 或 `ip:port` 处理，用 `strings.LastIndex(":")` 截断。
   IPv6 地址本身含冒号，`fe80::1` 会被截成 `fe80:`，导致 PASV 越界 panic。
   现在先用 `net.ParseIP` 判断——能解析为 IP 就原样返回（IPv6 也能正确得到）。

2. `cmd.go` — `commandPasv.Execute()`

   RFC 959 的 `PASV` 响应只能携带 IPv4 地址。上游遇到 IPv6 地址会把
   `"fe80::1"` 按 `.` 分割（只有 1 段）后取 `quads[1]`，直接 panic。
   现在对 IPv6 连接明确回 `522 Use EPSV for IPv6`，让客户端改用 `EPSV`
   （RFC 2428 规定的 IPv6 被动模式）。

3. `server.go` — `ServerOpts.Network`

   在 Windows 上，Go 1.22 的 `net.Listen("tcp", "0.0.0.0:端口")` 会创建
   IPv6 双栈通配监听，导致“仅 IPv4”模式实际上也能收 IPv6 连接。新增可选的
   `Network` 字段（`tcp` / `tcp4` / `tcp6`，默认 `tcp`），`ListenAndServe()`
   按它调用 `net.Listen`，并在 `serverOptsWithDefaults()` 中保留该字段。
   Easy-FTP-Server 在 `ipv4` 模式传 `tcp4`、`ipv6` 模式传 `tcp6`、`both`
   保持 `tcp`，从而让三个选项的监听地址族与界面描述一致。

除这三处外未做其它改动；逻辑与上游一致。
