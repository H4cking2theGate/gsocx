# gsocx

一个极简的 TCP 端口转发命令行工具。零依赖，单二进制，适合本地开发测试或临时转发需求。

- 监听本地地址，将入站连接透明转发到目标地址
- 双向数据拷贝，尽可能保持流式与半关闭语义
- 简洁日志，可选 verbose 模式
- 友好的超时控制

## 安装

你需要 Go 1.21+。

- 构建
  - 克隆仓库后执行：
    - `go build -o gsocx ./cmd/gsocx`

- 直接使用 `go install`（将 module 路径替换为你的实际仓库）：
  - `go install github.com/yourname/gsocx/cmd/gsocx@latest`

## 使用示例

- 基本用法（Flag）
  - `gsocx -l 0.0.0.0:13306 -t 127.0.0.1:3306`

- 位置参数（更简洁）
  - `gsocx 0.0.0.0:13306 127.0.0.1:3306`

- 查看版本
  - `gsocx -version`

- Verbose 日志
  - `gsocx -v -l :8080 -t 127.0.0.1:80`

- 自定义目标连接超时
  - `gsocx -timeout 10s -l :9000 -t 10.0.0.5:9000`

说明：
- `-l` 本地监听地址，支持 `:port` 简写
- `-t` 目标地址，必须为 `host:port`
- 支持 Ctrl+C 优雅退出

## 设计理念

- 只有必要的功能：稳健的 TCP 转发
- 代码简洁清晰：main 负责参数与监听，forwarder 负责连接与数据管道
- 使用 `io.Copy` 与半关闭（CloseWrite）确保连接自然结束
- 使用 `net.Dialer` 提供超时和 keepalive

## 常见问题

- Windows/Unix 都可运行吗？
  - 是的，使用标准库网络接口，支持主流平台。

- 为什么不支持 UDP/多目标规则/ACL？
  - 为保持工具极简与稳定，仅实现 TCP 基本转发。复杂需求建议使用专业代理或在此基础上扩展。

- 提升吞吐量的建议？
  - 默认已足够多数场景。可在高负载环境调大 OS 缓冲或增加系统文件描述符限制。

## 开源许可

MIT License。你可以自由修改与分发。