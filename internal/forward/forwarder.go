package forwarder

import (
	"io"
	"net"
	"time"
)

// DialTarget 建立到目标的连接，带超时
func DialTarget(network, address string, timeout time.Duration) (net.Conn, error) {
	d := net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}
	return d.Dial(network, address)
}

// Pipe 在两个连接之间双向拷贝数据，直到一方关闭。
// 返回从 a->b 和 b->a 的字节数。
func Pipe(a, b net.Conn) (ab, ba int64) {
	// 设置合理的 TCP keepalive 可在 Dial 时完成；这里保持简洁。

	// 半关闭逻辑：当一侧写入结束，关闭对端的读或写以尽快结束。
	abCh := make(chan int64, 1)
	baCh := make(chan int64, 1)

	go func() {
		n, _ := io.Copy(b, a)
		abCh <- n
		_ = shutdownWrite(b)
	}()

	go func() {
		n, _ := io.Copy(a, b)
		baCh <- n
		_ = shutdownWrite(a)
	}()

	ab = <-abCh
	ba = <-baCh
	return
}

func shutdownWrite(c net.Conn) error {
	type closeWriter interface {
		CloseWrite() error
	}
	if cw, ok := c.(closeWriter); ok {
		return cw.CloseWrite()
	}
	// 如果不支持半关闭，直接关闭连接由上层 defer 处理
	return nil
}
