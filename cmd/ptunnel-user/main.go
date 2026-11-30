// PortTunnel 用户端入口：单文件程序，启动内置本地控制台并维持隧道。
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"ptunnel/internal/useragent"
	"ptunnel/internal/userconsole"
)

var version = "dev"

func main() {
	var (
		cfgPath     string
		consoleAddr string
		noBrowser   bool
	)
	flag.StringVar(&cfgPath, "config", "", "配置文件路径（默认在系统配置目录）")
	flag.StringVar(&consoleAddr, "console-addr", "127.0.0.1:0", "控制台监听地址，主机固定为 127.0.0.1")
	flag.BoolVar(&noBrowser, "no-browser", false, "不自动打开浏览器")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	dir, err := resolveConfigDir(cfgPath)
	if err != nil {
		logger.Error("确定配置目录失败", "err", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		logger.Error("创建配置目录失败", "dir", dir, "err", err)
		os.Exit(1)
	}
	if cfgPath == "" {
		cfgPath = filepath.Join(dir, "config.yaml")
	}

	ag, err := useragent.New(cfgPath, logger, version)
	if err != nil {
		logger.Error("加载配置失败", "err", err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go ag.Run(ctx)

	ln, err := listenLoopback(consoleAddr)
	if err != nil {
		logger.Error("控制台监听失败", "err", err)
		os.Exit(1)
	}
	srv := &http.Server{Handler: userconsole.New(ag, dir, logger).Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("控制台服务异常", "err", err)
		}
	}()

	url := "http://" + ln.Addr().String() + "/"
	logger.Info("用户端已启动", "console", url, "config", cfgPath, "version", version)
	if !noBrowser {
		openBrowser(url)
	}

	<-ctx.Done()
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelShutdown()
	_ = srv.Shutdown(shutdownCtx)
	logger.Info("用户端已退出")
}

// resolveConfigDir 返回配置目录：未指定 -config 时使用系统配置目录。
func resolveConfigDir(cfgPath string) (string, error) {
	if cfgPath != "" {
		abs, err := filepath.Abs(cfgPath)
		if err != nil {
			return "", err
		}
		return filepath.Dir(abs), nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "ptunnel-user"), nil
}

// listenLoopback 强制在 127.0.0.1 上监听；只保留用户指定的端口。
func listenLoopback(addr string) (net.Listener, error) {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		port = "0"
	}
	if strings.TrimSpace(port) == "" {
		port = "0"
	}
	return net.Listen("tcp", net.JoinHostPort("127.0.0.1", port))
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		slog.Warn("无法自动打开浏览器，请手动访问", "url", url, "err", err)
		return
	}
	go func() { _ = cmd.Wait() }()
}
