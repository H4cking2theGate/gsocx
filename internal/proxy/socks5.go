package proxy

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	socks5 "github.com/armon/go-socks5"
)

func StartSocks5(listen, user, pass string, dialTimeout time.Duration, verbose bool) error {
	conf := &socks5.Config{}

	// 可选用户名密码认证
	if user != "" || pass != "" {
		cred := socks5.StaticCredentials{user: pass}
		conf.AuthMethods = []socks5.Authenticator{
			socks5.UserPassAuthenticator{Credentials: cred},
		}
		if verbose {
			log.Printf("[socks5] auth enabled: user set=%v pass set=%v", user != "", pass != "")
		}
	}

	// 自定义拨号（带超时 + keepalive）
	dialer := &net.Dialer{Timeout: dialTimeout, KeepAlive: 30 * time.Second}
	conf.Dial = func(ctx context.Context, network, addr string) (net.Conn, error) {
		start := time.Now()
		c, err := dialer.DialContext(ctx, network, addr)
		if verbose {
			if err != nil {
				log.Printf("[socks5] dial fail: network=%s addr=%s err=%v", network, addr, err)
			} else {
				log.Printf("[socks5] dial ok: network=%s addr=%s rtt=%s", network, addr, time.Since(start))
			}
		}
		return c, err
	}

	srv, err := socks5.New(conf)
	if err != nil {
		return fmt.Errorf("create socks5 server: %w", err)
	}

	ln, err := net.Listen("tcp", listen)
	if err != nil {
		return fmt.Errorf("listen %s: %w", listen, err)
	}
	if verbose {
		log.Printf("[socks5] listening on %s", listen)
	}

	// 包装 listener，记录每个入站连接与关闭
	if verbose {
		ln = &loggedListener{Listener: ln}
	}

	return srv.Serve(ln)
}

type loggedListener struct {
	net.Listener
}

func (l *loggedListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	log.Printf("[socks5] incoming conn from %s", c.RemoteAddr())
	return &loggedConn{Conn: c, acceptedAt: time.Now()}, nil
}

type loggedConn struct {
	net.Conn
	acceptedAt time.Time
}

func (c *loggedConn) Close() error {
	err := c.Conn.Close()
	log.Printf("[socks5] conn closed remote=%s alive=%s err=%v", c.RemoteAddr(), time.Since(c.acceptedAt), err)
	return err
}
