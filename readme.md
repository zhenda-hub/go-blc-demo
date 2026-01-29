# 简单区块链应用

这是一个用Go语言实现的简单区块链应用，支持工作量证明（Proof of Work）机制。

## 功能特性

- 创建区块链并添加新区块
- 实现工作量证明（PoW）算法
- 提供HTTP API接口
- 支持获取所有区块和添加新区块

## 技术栈

- Go 1.25.5
- 标准库：crypto/sha256, encoding/hex, encoding/json, net/http

## 安装

确保你已经安装了Go语言环境（版本1.25.5或更高）。

```bash
git clone <repository-url>
cd go-pj
go mod tidy
```

## 运行

```bash
go run .
```

服务器将在端口8080启动。

## API接口

### 获取所有区块

```
GET /blocks
```

返回JSON格式的所有区块列表。

### 添加新区块

```
GET /add?data=<数据>
```

添加一个包含指定数据的区块。工作量证明将自动计算。

## 项目结构

- `main.go`: 主程序，HTTP服务器和API处理
- `blockchain.go`: 区块链核心逻辑
- `pow.go`: 工作量证明实现
- `go.mod`: Go模块定义

## 许可证

MIT License





