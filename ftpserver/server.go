package ftpserver

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/goftp/server"
)

// 监听模式
const (
	ListenIPv4 = "ipv4" // 仅监听 IPv4
	ListenIPv6 = "ipv6" // 仅监听 IPv6（链路本地地址 fe80::）
	ListenBoth = "both" // 同时监听 IPv4 和 IPv6
)

// NormalizeListenMode 返回规范化后的监听模式，未知值一律按 IPv4 处理
func NormalizeListenMode(mode string) string {
	switch mode {
	case ListenIPv6, ListenBoth:
		return mode
	default:
		return ListenIPv4
	}
}

type FTPServer struct {
	rootDir    string
	username   string
	password   string
	port       string
	listenMode string
	server     *server.Server
	mu         sync.Mutex
	logFile    *os.File
}

// 创建新的 FTP 服务器实例
func NewFTPServer(rootDir string) *FTPServer {
	return &FTPServer{
		rootDir:    rootDir,
		username:   "admin",
		password:   "123456",
		port:       "2121",
		listenMode: ListenIPv4,
	}
}

// 设置认证凭据
func (s *FTPServer) SetCredentials(username, password string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.username = username
	s.password = password
}

// 设置端口
func (s *FTPServer) SetPort(port string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.port = port
}

// 设置监听模式
func (s *FTPServer) SetListenMode(mode string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.listenMode = NormalizeListenMode(mode)
}

// 实现 Auth 接口
type ftpAuth struct {
	username string
	password string
}

func (auth *ftpAuth) CheckPasswd(user, pass string) (bool, error) {
	return user == auth.username && pass == auth.password, nil
}

// 自定义 FileInfo 实现
type fileInfo struct {
	os.FileInfo
}

func (f *fileInfo) Group() string {
	return "group"
}

func (f *fileInfo) Owner() string {
	return "owner"
}

func newFileInfo(info os.FileInfo) *fileInfo {
	return &fileInfo{FileInfo: info}
}

// 实现 DriverFactory 接口
type ftpDriverFactory struct {
	rootDir string
}

func (f *ftpDriverFactory) NewDriver() (server.Driver, error) {
	return &ftpDriver{rootDir: f.rootDir}, nil
}

// 实现 Driver 接口
type ftpDriver struct {
	rootDir string
	conn    *server.Conn
}

func (driver *ftpDriver) Init(conn *server.Conn) {
	driver.conn = conn
}

func (driver *ftpDriver) Stat(path string) (server.FileInfo, error) {
	info, err := os.Stat(driver.realPath(path))
	if err != nil {
		return nil, err
	}
	return newFileInfo(info), nil
}

func (driver *ftpDriver) ChangeDir(path string) error {
	if path == "/" {
		return nil
	}

	info, err := os.Stat(driver.realPath(path))
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}
	return nil
}

func (driver *ftpDriver) ListDir(path string, callback func(server.FileInfo) error) error {
	dir, err := os.Open(driver.realPath(path))
	if err != nil {
		return err
	}
	defer dir.Close()

	entries, err := dir.Readdir(-1)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if err := callback(newFileInfo(entry)); err != nil {
			return err
		}
	}
	return nil
}

func (driver *ftpDriver) DeleteDir(path string) error {
	return os.RemoveAll(driver.realPath(path))
}

func (driver *ftpDriver) DeleteFile(path string) error {
	return os.Remove(driver.realPath(path))
}

func (driver *ftpDriver) Rename(oldPath, newPath string) error {
	return os.Rename(driver.realPath(oldPath), driver.realPath(newPath))
}

func (driver *ftpDriver) MakeDir(path string) error {
	return os.MkdirAll(driver.realPath(path), 0755)
}

func (driver *ftpDriver) GetFile(path string, offset int64) (int64, io.ReadCloser, error) {
	file, err := os.Open(driver.realPath(path))
	if err != nil {
		return 0, nil, err
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return 0, nil, err
	}

	if offset > 0 {
		_, err = file.Seek(offset, io.SeekStart)
		if err != nil {
			file.Close()
			return 0, nil, err
		}
	}

	return info.Size() - offset, file, nil
}

func (driver *ftpDriver) PutFile(path string, data io.Reader, append bool) (int64, error) {
	var flag int
	if append {
		flag = os.O_WRONLY | os.O_APPEND | os.O_CREATE
	} else {
		flag = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}

	file, err := os.OpenFile(driver.realPath(path), flag, 0644)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	bytes, err := io.Copy(file, data)
	if err != nil {
		return 0, err
	}

	return bytes, nil
}

func (driver *ftpDriver) realPath(path string) string {
	return filepath.Join(driver.rootDir, path)
}

// isLANInterface 判断网卡是否像真实局域网网卡（以太网/Wi-Fi）。
// VPN/代理的 TUN 等虚拟网卡通常没有硬件地址，
// 它们可能抢走默认路由，但不适合作为对外公布的局域网地址。
func isLANInterface(iface net.Interface) bool {
	return iface.Flags&net.FlagUp != 0 &&
		iface.Flags&net.FlagLoopback == 0 &&
		iface.Flags&net.FlagPointToPoint == 0 &&
		len(iface.HardwareAddr) > 0
}

// bestLANIPv4 从给定网卡中挑出最合适的 IPv4。
// 物理网卡优先，并优先选择承载默认路由（defaultIP）且是私有地址的网卡。
func bestLANIPv4(ifaces []net.Interface, defaultIP string, physicalOnly bool) string {
	best, bestScore := "", -1
	for _, iface := range ifaces {
		if physicalOnly {
			if !isLANInterface(iface) {
				continue
			}
		} else if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ip := addrIP(addr)
			if ip == nil || ip.To4() == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			ipStr := ip.String()
			score := 0
			if ip.IsPrivate() {
				score += 4
			}
			if ipStr == defaultIP {
				score += 8
			}
			if !strings.HasSuffix(ipStr, ".1") {
				score++
			}
			if score > bestScore {
				bestScore, best = score, ipStr
			}
		}
	}
	return best
}

// GetServerIP returns the server's LAN IPv4 address.
//
// 不能直接采用 UDP 拨号 8.8.8.8 得到的本地地址：代理的 TUN 网卡
// （例如某些 TUN 网卡的 198.18.0.1）可能拿走默认路由，导致界面显示一个
// 局域网其他设备无法访问的地址。因此优先选择真实局域网网卡的 IPv4；
// 只有在不存在物理网卡时才回退到 TUN/虚拟网卡。
func (s *FTPServer) GetServerIP() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "localhost"
	}
	defaultIP := ""
	if conn, dialErr := net.Dial("udp", "8.8.8.8:53"); dialErr == nil {
		if localAddr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
			defaultIP = localAddr.IP.String()
		}
		conn.Close()
	}
	if ip := bestLANIPv4(ifaces, defaultIP, true); ip != "" {
		return ip
	}
	if ip := bestLANIPv4(ifaces, defaultIP, false); ip != "" {
		return ip
	}
	if defaultIP != "" {
		return defaultIP
	}
	return "localhost"
}

// addrIP 从 net.Addr 中取出 IP，取不到时返回 nil
func addrIP(addr net.Addr) net.IP {
	switch v := addr.(type) {
	case *net.IPNet:
		return v.IP
	case *net.IPAddr:
		return v.IP
	}
	return nil
}

// bestLinkLocalIPv6 在候选网卡中选出最合适的 IPv6 链路本地地址（带 zone）。
func bestLinkLocalIPv6(ifaces []net.Interface, primaryIP string, physicalOnly bool) string {
	best, bestScore := "", -1
	for _, iface := range ifaces {
		if physicalOnly {
			if !isLANInterface(iface) {
				continue
			}
		} else if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		linkLocal := ""
		hasPrimary, hasGlobal := false, false
		for _, addr := range addrs {
			ip := addrIP(addr)
			if ip == nil {
				continue
			}
			switch {
			case ip.To4() == nil && ip.IsLinkLocalUnicast():
				if linkLocal == "" {
					linkLocal = ip.String()
				}
			case ip.String() == primaryIP:
				hasPrimary = true
			case ip.To4() == nil && ip.IsGlobalUnicast():
				hasGlobal = true
			}
		}
		if linkLocal == "" {
			continue
		}
		// 优先选择承载默认路由（primaryIP）的网卡，其次是有全局 IPv6 地址的网卡
		score := 0
		if hasGlobal {
			score += 2
		}
		if hasPrimary {
			score += 4
		}
		if score > bestScore {
			bestScore = score
			best = fmt.Sprintf("%s%%%d", linkLocal, iface.Index)
		}
	}
	return best
}

// getLinkLocalIPv6 返回本机真实局域网网卡的 IPv6 链路本地地址（带 zone），
// 例如 fe80::1%11。仅当不存在物理网卡时才回退到 TUN/虚拟网卡。
func (s *FTPServer) getLinkLocalIPv6() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	primaryIP := s.GetServerIP()
	if ip := bestLinkLocalIPv6(ifaces, primaryIP, true); ip != "" {
		return ip
	}
	return bestLinkLocalIPv6(ifaces, primaryIP, false)
}

// hostname 返回当前监听模式对应的监听地址
func (s *FTPServer) hostname() string {
	switch NormalizeListenMode(s.listenMode) {
	case ListenIPv6:
		return s.getLinkLocalIPv6()
	case ListenBoth:
		return "::"
	default:
		return "0.0.0.0"
	}
}

// withoutZoneID 去掉本机链路本地地址的作用域 ID（%网卡序号）。
// 绑定和本机路由仍使用带 zone 的地址；但界面/复制出来的是给同一局域网
// 其他电脑或打印机使用的地址，服务器的网卡序号对其它主机没有意义。
func withoutZoneID(ip string) string {
	if i := strings.IndexByte(ip, '%'); i >= 0 {
		return ip[:i]
	}
	return ip
}

// GetServerAddresses 返回当前监听模式下可供复制、分享的 FTP 地址。
// IPv6 返回不带 %网卡序号 的链路本地地址（例如 ftp://[fe80::1]:2121）。
func (s *FTPServer) GetServerAddresses() []string {
	port := s.port
	if port == "" {
		port = "2121"
	}

	switch NormalizeListenMode(s.listenMode) {
	case ListenIPv6:
		if ip := s.getLinkLocalIPv6(); ip != "" {
			return []string{fmt.Sprintf("ftp://[%s]:%s", withoutZoneID(ip), port)}
		}
	case ListenBoth:
		var addresses []string
		if ip := s.GetServerIP(); ip != "" {
			addresses = append(addresses, fmt.Sprintf("ftp://%s:%s", ip, port))
		}
		if ip := s.getLinkLocalIPv6(); ip != "" {
			addresses = append(addresses, fmt.Sprintf("ftp://[%s]:%s", withoutZoneID(ip), port))
		}
		return addresses
	default:
		if ip := s.GetServerIP(); ip != "" {
			return []string{fmt.Sprintf("ftp://%s:%s", ip, port)}
		}
	}
	return nil
}

// 启动 FTP 服务器
func (s *FTPServer) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.server != nil {
		return fmt.Errorf("server is already running")
	}

	// 设置日志
	logDir := "logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %v", err)
	}

	// 每次启动时创建新的日志文件
	logPath := filepath.Join(logDir, "ftpserver.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to create log file: %v", err)
	}
	s.logFile = logFile

	// 设置日志输出到文件和控制台
	log.SetOutput(io.MultiWriter(os.Stdout, logFile))
	log.SetFlags(log.Ldate | log.Ltime)

	// 创建驱动工厂
	factory := &ftpDriverFactory{
		rootDir: s.rootDir,
	}

	// 服务器配置
	hostname := s.hostname()
	if hostname == "" {
		return fmt.Errorf("no IPv6 link-local address found")
	}
	// Go 在 Windows 上对 "tcp" + "0.0.0.0" 可能创建 IPv6 双栈通配监听，
	// 不能真正实现“仅 IPv4”。用 tcp4/tcp6 明确限制监听地址族。
	network := "tcp"
	switch NormalizeListenMode(s.listenMode) {
	case ListenIPv4:
		network = "tcp4"
	case ListenIPv6:
		network = "tcp6"
	}
	opts := &server.ServerOpts{
		Name:    "Easy FTP Server",
		Factory: factory,
		Port: func() int {
			port, err := strconv.Atoi(s.port)
			if err != nil {
				return 2121 // 默认端口
			}
			return port
		}(),
		Hostname: hostname,
		Network:  network,
		Auth:     &ftpAuth{username: s.username, password: s.password},
	}

	// 创建服务器
	srv := server.NewServer(opts)
	if srv == nil {
		return fmt.Errorf("failed to create server")
	}
	s.server = srv

	// 启动服务器
	log.Printf("Starting FTP server on port %s...\n", s.port)
	go func() {
		if err := s.server.ListenAndServe(); err != nil {
			log.Printf("FTP server error: %v\n", err)
		}
	}()

	return nil
}

// 停止 FTP 服务器
func (s *FTPServer) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.server == nil {
		return fmt.Errorf("server is not running")
	}

	if err := s.server.Shutdown(); err != nil {
		return fmt.Errorf("failed to stop server: %v", err)
	}

	// 关闭日志文件
	if s.logFile != nil {
		s.logFile.Close()
		s.logFile = nil
	}

	s.server = nil
	return nil
}
