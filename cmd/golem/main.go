package main

import (
	"fmt"
	"os"

	plugintemplate "github.com/golemwx/plugin-template"
)

// main 执行 golem 插件命令并在失败时返回非零状态
func main() {
	if err := plugintemplate.Run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "错误：", err)
		os.Exit(1)
	}
}
