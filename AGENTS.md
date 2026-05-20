# Agent Notes

## 项目定位

`ulogo` 是 `PX4/pyulog` 的 Go-native 兼容实现。工作时优先保持：

- 行为对齐 pyulog 的公开 API/CLI。
- Go 包 API 简洁、可嵌入。
- 每个兼容点都有上游样例或 golden output 作为测试锚点。

## 开发约束

- 不直接大段翻译 Python 源码；以 ULog 文件格式和 pyulog 外部行为为依据重写。
- 新增 pyulog 兼容能力时，同时补 `testdata/pyulog` 样例或 golden test。
- 避免引入不必要依赖；当前 V0 只使用 Go 标准库。
- 修改后至少运行 `go test ./...`，涉及 CLI 时补跑对应 `go run ./cmd/...`。
