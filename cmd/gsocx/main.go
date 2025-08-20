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
)

var (
	version = "0.1.0"
)

func main() {
	var (
		listenAddr string
		targetAddr string
		verbose    bool
		showVer    bool
		timeout    time.Duration
	)

	flag.StringVar(&listenAddr, "l", "", "local listen address (e.g. 0.0.0.0:13306)")
	flag.StringVar(&targetAddr, "t", "", "target address to forward to (e.g. 127.0.0.1:3306)")
	flag.BoolVar(&verbose, "v", false, "enable verbose logging")
	flag.DurationVar(&timeout, "timeout", 30*time.Second, "dial timeout for target connection")
	flag.BoolVar(&showVer, "version", false, "show version and exit")
	flag.Parse()

	if showVer {
		fmt.Println(version)
		return
	}

	// 也支持位置参数: gsocx [listen] [target]
	if listenAddr == "" || targetAddr == "" {
		args := flag.Args()
		if len(args) == 2 {
			listenAddr = args[0]
			targetAddr = args[1]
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
				// 如果是关闭导致的错误，退出循环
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
	fmt.Fprintf(os.Stderr, "Usage:\n  gsocx -l 0.0.0.0:13306 -t 127.0.0.1:3306\n  gsocx [listen] [target]\n\nFlags:\n")
	flag.PrintDefaults()
}

func hasPort(addr string) bool {
	// rudimentary check for host:port
	return strings.Count(addr, ":") >= 1 && !strings.HasSuffix(addr, ":")
}

func isClosedErr(err error) bool {
	// portable check for listener close
	ne, ok := err.(net.Error)
	if ok && !ne.Temporary() {
		return true
	}
	// Fallback: string contains "closed"
	return strings.Contains(strings.ToLower(err.Error()), "closed")
}
