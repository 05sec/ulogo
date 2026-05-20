# ulogo 项目基线

`ulogo` 是一个 Go 版本的 PX4 ULog 解析库，目标是像 `flashrom-go` 对齐 `flashrom` 那样，对齐 `PX4/pyulog` 的核心能力和命令行体验。

## 当前定位

- Go module：`github.com/05sec/ulogo`
- 上游兼容目标：`PX4/pyulog`
- 主要输入格式：PX4 ULog `.ulg`
- 第一优先级：库 API 可嵌入、CLI 可替换常见 pyulog 使用方式、测试样例能与 pyulog 输出对齐
- 非目标：第一版不承诺一次性覆盖 pyulog 的 DB、ROS bag、KML 和写回能力

## V0 能力边界

已初始化：

- 读取 ULog 头部、flags、format、info、info multiple、parameter、parameter default、logging、tagged logging、dropout、data message。
- 展平 ULog 嵌套消息格式，按 topic/multi id 输出 `Dataset`。
- 提供 `ulog_info`、`ulog_messages`、`ulog_params`、`ulog2csv` 四个 Go CLI 入口。
- 完整保留 pyulog 上游 `test/` 目录到 `testdata/pyulog/`。
- 使用 pyulog 上游样例和 golden output 对齐 `ulog_info`、`ulog_messages`。
- 支持 PX4 events 日志内嵌 metadata 的离线解码。

暂未覆盖：

- `write_ulog` 等价写回。
- `ulog2kml`、`ulog2rosbag`、`ulog_extract_gps_dump`。
- pyulog DB/migration 能力。
- 复杂损坏文件的 sync recovery 完整行为。

## 本地验证

```bash
go test ./...
go vet ./...
go run ./cmd/ulog_info -v testdata/pyulog/sample.ulg
go run ./cmd/ulog_messages testdata/pyulog/sample.ulg
```
