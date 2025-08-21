# gsocx

gsocx 是一个轻量的 TCP 端口转发工具，提供可选的 SOCKS5 代理子命令，适用于本地调试与简单转发场景。项目为个人维护，功能聚焦、依赖精简。

版本: 0.1.0

功能
- TCP 端口转发：监听本地地址并转发到目标地址
- SOCKS5 代理：可选用户名/密码认证
- 可配置拨号超时与 TCP keepalive
- 可选 verbose 日志：协助排查连接与拨号问题

环境要求
- Go 1.20 或更高版本

构建
- 在仓库根目录执行：
  - go build -o gsocx ./cmd/gsocx
- 说明：
  - 首次构建会自动拉取依赖（依据 go.mod/go.sum）
  - 如需更小的二进制：
    - go build -trimpath -ldflags "-s -w" -o gsocx ./cmd/gsocx

用法

1) 端口转发
- 通过标志：
  - ./gsocx -l 0.0.0.0:13306 -t 127.0.0.1:3306
- 通过位置参数：
  - ./gsocx 0.0.0.0:13306 127.0.0.1:3306
- 常用选项：
  - -v 启用详细日志
  - -timeout 30s 设置上游拨号超时
  - -version 显示版本

2) SOCKS5 代理
- 基本启动：
  - ./gsocx socks5 --listen 127.0.0.1:1080
- 启用认证：
  - ./gsocx socks5 --listen 0.0.0.0:1080 --user alice --pass secret
- 启用详细日志：
  - ./gsocx socks5 --listen 127.0.0.1:1080 -v
- 验证示例：
  - curl --socks5 127.0.0.1:1080 http://example.com
  - curl --socks5 127.0.0.1:1080 --proxy-user alice:secret http://example.com

日志
- 未开启 -v：仅输出必要信息（启动、错误）
- 开启 -v：输出入站连接、拨号成功/失败、时延、连接关闭等详细信息
- 日志使用标准库 log.Printf，与端口转发模式保持一致

注意事项
- 不建议在公网以无认证方式运行 SOCKS5
- 当前仅支持 TCP，UDP 尚未实现
- 端口转发模式支持优雅退出；SOCKS5 模式为长循环服务，退出由外部信号管理

项目结构（简要）
- cmd/gsocx/main.go 程序入口与子命令解析
- internal/forward/ 转发逻辑
- internal/proxy/socks5.go SOCKS5 服务实现与 verbose 日志支持