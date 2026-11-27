# Golem 插件模板

这是 `task init:<id>` 使用的独立模板仓库。将本目录的内容上传到 `github.com/golemwx/golem-plugin-template` 的默认分支；不需要启用 GitHub 的 Template repository 选项

| 仓库根目录文件 | 初始化后的文件 | 用途 |
| --- | --- | --- |
| `go.mod.tmpl` | `go.mod` | 声明插件模块路径及 SDK 版本 |
| `main.go.tmpl` | `main.go` | 定义插件元数据、文本订阅、消息能力、消费回调和启动入口 |
| `README.md.tmpl` | `README.md` | 生成带插件 ID、默认行为和构建说明的插件文档 |

初始化器只读取这三个模板文件，将字面标记 `{{.ID}}` 替换为插件 ID，不复制模板仓库 README 或 Git 历史。固定的 Go 类型名允许使用 `daily-news` 等带连字符的 ID

模板通过 `Subscriptions()` 以消费者模式订阅 `topic.MessageText`。例如，启用 `daily-news` 插件后，发送普通文本 `daily-news ping`（不带 `/`），`OnConsume` 会使用宿主注入的 `message.Ability` 向原会话回复 `pong`。仅回复成功才算已消费；不匹配的文本和出站消息均不处理

发布后，在**插件合集目录**运行 `task init:daily-news`，再运行 `task build:daily-news`。模板更新只影响以后初始化的模块，不修改已有插件
