# Golem 插件模板与命令行工具

本仓库提供插件项目模板和 `golem` 命令行工具。安装方式：

```powershell
go install github.com/golemwx/plugin-template/cmd/golem@latest
```

在插件合集目录中创建并构建插件：

```powershell
golem plugin init daily-news
golem plugin build daily-news
golem plugin build daily-news -os=linux -arch=amd64
```

初始化会在当前目录生成 `golem-plugin-<id>`。有活动的 `go.work` 时会将模块加入工作区；否则执行 `go mod tidy`。构建产物写入当前目录的 `plugins/`，文件名为 `golem-plugin-<id>`，目标系统为 Windows 时添加 `.exe` 后缀。

| 仓库根目录文件 | 初始化后的文件 | 用途 |
| --- | --- | --- |
| `go.mod.tmpl` | `go.mod` | 声明插件模块路径及 SDK 版本 |
| `main.go.tmpl` | `main.go` | 定义插件元数据、文本订阅、消息能力、消费回调和启动入口 |
| `README.md.tmpl` | `README.md` | 生成带插件 ID、默认行为和构建说明的插件文档 |

初始化器将这三个内嵌模板文件中的字面标记 `{{.ID}}` 替换为插件 ID，不复制模板仓库 README 或 Git 历史。固定的 Go 类型名允许使用 `daily-news` 等带连字符的 ID

模板通过 `Subscriptions()` 以消费者模式订阅 `topic.MessageText`。例如，启用 `daily-news` 插件后，发送普通文本 `daily-news ping`（不带 `/`），`OnConsume` 会使用宿主注入的 `message.Ability` 向原会话回复 `pong`。仅回复成功才算已消费；不匹配的文本和出站消息均不处理

模板更新只影响以后初始化的模块，不修改已有插件。插件 ID 使用 1 至 64 个英文字母、数字、`-` 或 `_`；保留名称（如 `all`、Windows 设备名和 `v1`）不可使用
