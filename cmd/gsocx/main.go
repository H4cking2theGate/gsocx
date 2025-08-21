package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	forwarder "github.com/H4cking2theGate/gsocx/internal/forward"
	"github.com/H4cking2theGate/gsocx/internal/proxy"
)

var (
	version = "0.1.0"
)

func main() {
	// 子命令分发：若第一个参数是 "socks5"，进入 socks5 模式；否则走原先端口转发逻辑
	if len(os.Args) > 1 && os.Args[1] == "socks5" {
		socks5Cmd(os.Args[2:])
		return
	}
	// 默认：端口转发模式（保持与你原先完全一致的行为）
	forwardMode(os.Args[1:])
}

func socks5Cmd(args []string) {
	fs := flag.NewFlagSet("socks5", flag.ExitOnError)
	var listen, user, pass string
	var dialTimeout time.Duration
	var verbose bool

	fs.StringVar(&listen, "listen", "127.0.0.1:1080", "listen address, e.g. 127.0.0.1:1080")
	fs.StringVar(&user, "user", "", "username (optional)")
	fs.StringVar(&pass, "pass", "", "password (optional)")
	fs.DurationVar(&dialTimeout, "dial-timeout", 10*time.Second, "upstream dial timeout")
	fs.BoolVar(&verbose, "v", false, "enable verbose logging")
	_ = fs.Parse(args)

	if verbose {
		log.Printf("SOCKS5 starting: listen=%s dial-timeout=%s auth=%v", listen, dialTimeout, user != "" || pass != "")
	} else {
		log.Printf("SOCKS5 starting on %s", listen)
	}

	if err := proxy.StartSocks5(listen, user, pass, dialTimeout, verbose); err != nil {
		log.Fatal(err)
	}
}

func forwardMode(args []string) {
	// 保留你原来的 flags 和逻辑
	var (
		listenAddr string
		targetAddr string
		verbose    bool
		showVer    bool
		timeout    time.Duration
	)

	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	flag.StringVar(&listenAddr, "l", "", "local listen address (e.g. 0.0.0.0:13306)")
	flag.StringVar(&targetAddr, "t", "", "target address to forward to (e.g. 127.0.0.1:3306)")
	flag.BoolVar(&verbose, "v", false, "enable verbose logging")
	flag.DurationVar(&timeout, "timeout", 30*time.Second, "dial timeout for target connection")
	flag.BoolVar(&showVer, "version", false, "show version and exit")
	_ = flag.CommandLine.Parse(args)

	if showVer {
		fmt.Println(version)
		return
	}

	// 也支持位置参数: gsocx [listen] [target]
	if listenAddr == "" || targetAddr == "" {
		pos := flag.CommandLine.Args()
		if len(pos) == 2 {
			listenAddr = pos[0]
			targetAddr = pos[1]
		}
	}

	if listenAddr == "" || targetAddr == "" {
		usage()
		os.Exit(2)
	}

	// 简单校验
	if !hasPort(listenAddr) || !hasPort(targetAddr) {
		log.Fatalf("invalid address: listen=%q target=%q, must be host:port", listenAddr, targetAddr)
	}

	l, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", listenAddr, err)
	}
	defer l.Close()

	log.Printf("gsocx %s listening on %s -> %s", version, listenAddr, targetAddr)

	// 优雅退出
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	// 接受循环
	errCh := make(chan error, 1)
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				if isClosedErr(err) {
					errCh <- nil
					return
				}
				log.Printf("accept error: %v", err)
				continue
			}

			go func(c net.Conn) {
				defer c.Close()

				rc, err := forwarder.DialTarget("tcp", targetAddr, timeout)
				if err != nil {
					if verbose {
						log.Printf("dial target %s failed: %v", targetAddr, err)
					}
					return
				}
				defer rc.Close()

				if verbose {
					log.Printf("connected %s -> %s", c.RemoteAddr(), targetAddr)
				}

				bytesA, bytesB := forwarder.Pipe(c, rc)
				if verbose {
					log.Printf("closed %s <-> %s tx=%dB rx=%dB", c.RemoteAddr(), targetAddr, bytesA, bytesB)
				}
			}(conn)
		}
	}()

	select {
	case <-stop:
		_ = l.Close()
		log.Println("shutting down...")
	case err := <-errCh:
		if err != nil {
			log.Fatalf("accept loop error: %v", err)
		}
	}
}

func usage() {
	fmt.Fprintf(os.Stderr,
		"Usage:\n  gsocx -l 0.0.0.0:13306 -t 127.0.0.1:3306\n  gsocx [listen] [target]\n  gsocx socks5 --listen 127.0.0.1:1080 [--user u --pass p] [--dial-timeout 10s]\n\nFlags:\n")
	flag.PrintDefaults()
}

func hasPort(addr string) bool {
	return strings.Count(addr, ":") >= 1 && !strings.HasSuffix(addr, ":")
}

func isClosedErr(err error) bool {
	ne, ok := err.(net.Error)
	if ok && !ne.Temporary() {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "closed")
}
