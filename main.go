package plugintemplate

import (
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

//go:embed *.tmpl
var pluginTemplates embed.FS

var (
	pluginIDPattern   = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	reservedIDPattern = regexp.MustCompile(`(?i)^(all|con|prn|aux|nul|com[1-9]|lpt[1-9])$|^v(1|0[0-9]*)$`)
)

// Run 解析并执行插件初始化或构建命令
func Run(args []string, stdout, stderr io.Writer) error {
	if len(args) < 2 || args[0] != "plugin" {
		return errors.New("用法：golem plugin <init|build> <id> [选项]")
	}

	switch args[1] {
	case "init":
		if len(args) != 3 {
			return errors.New("用法：golem plugin init <id>")
		}
		if err := initPlugin(args[2], stderr); err != nil {
			return err
		}
		_, err := fmt.Fprintf(stdout, "已创建 golem-plugin-%s\n", args[2])
		return err
	case "build":
		id, targetOS, targetArch, err := parseBuildArgs(args[2:])
		if err != nil {
			return err
		}
		output, err := buildPlugin(id, targetOS, targetArch, stderr)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(stdout, "插件 [%s] 构建完成：%s\n", id, output)
		return err
	default:
		return errors.New("未知插件命令：" + args[1] + "；用法：golem plugin <init|build> <id> [选项]")
	}
}

// parseBuildArgs 解析插件 ID 与可出现在 ID 前后的交叉编译选项
func parseBuildArgs(args []string) (string, string, string, error) {
	var options []string
	var positional []string

	for index := 0; index < len(args); index++ {
		argument := args[index]
		if argument == "--" {
			positional = append(positional, args[index+1:]...)
			break
		}

		if argument == "-os" || argument == "--os" || argument == "-arch" || argument == "--arch" {
			if index+1 >= len(args) {
				return "", "", "", fmt.Errorf("选项 %s 缺少值", argument)
			}
			options = append(options, argument, args[index+1])
			index++
			continue
		}

		if strings.HasPrefix(argument, "-os=") || strings.HasPrefix(argument, "--os=") ||
			strings.HasPrefix(argument, "-arch=") || strings.HasPrefix(argument, "--arch=") || strings.HasPrefix(argument, "-") {
			options = append(options, argument)
			continue
		}

		positional = append(positional, argument)
	}

	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	targetOS := flags.String("os", runtime.GOOS, "目标操作系统")
	targetArch := flags.String("arch", runtime.GOARCH, "目标处理器架构")
	if err := flags.Parse(options); err != nil {
		return "", "", "", err
	}
	if len(positional) != 1 {
		return "", "", "", errors.New("用法：golem plugin build <id> [-os=<os>] [-arch=<arch>]")
	}
	if err := validatePluginID(positional[0]); err != nil {
		return "", "", "", err
	}
	return positional[0], *targetOS, *targetArch, nil
}

// initPlugin 根据内嵌模板创建模块，并登记工作区或整理模块依赖
func initPlugin(id string, stderr io.Writer) (err error) {
	if err := validatePluginID(id); err != nil {
		return err
	}

	destination := "golem-plugin-" + id
	if _, err := os.Lstat(destination); err == nil {
		return fmt.Errorf("%s 已存在，不会覆盖", destination)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.Mkdir(destination, 0o755); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.RemoveAll(destination))
		}
	}()

	if err := renderPlugin(destination, id); err != nil {
		return err
	}

	workspace, err := exec.Command("go", "env", "GOWORK").Output()
	if err != nil {
		return fmt.Errorf("检测 Go 工作区：%w", err)
	}
	var command *exec.Cmd
	if activeWorkspace := strings.TrimSpace(string(workspace)); activeWorkspace != "" && activeWorkspace != "off" {
		command = exec.Command("go", "work", "use", "./"+destination)
	} else {
		command = exec.Command("go", "-C", destination, "mod", "tidy")
	}
	command.Stderr = stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("初始化 Go 模块：%w", err)
	}
	return nil
}

// renderPlugin 将内嵌模板渲染到已创建的插件目录
func renderPlugin(destination, id string) error {
	for _, name := range []string{"go.mod", "main.go", "README.md"} {
		content, err := pluginTemplates.ReadFile(name + ".tmpl")
		if err != nil {
			return fmt.Errorf("读取模板：%w", err)
		}
		if !strings.Contains(string(content), "{{.ID}}") {
			return fmt.Errorf("%s.tmpl 缺少 {{.ID}} 标记", name)
		}

		rendered := strings.ReplaceAll(string(content), "{{.ID}}", id)
		if err := os.WriteFile(filepath.Join(destination, name), []byte(rendered), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// buildPlugin 编译指定插件并将二进制写入当前目录的 plugins 子目录
func buildPlugin(id, targetOS, targetArch string, stderr io.Writer) (string, error) {
	if err := validatePluginID(id); err != nil {
		return "", err
	}
	if targetOS == "" || targetArch == "" {
		return "", errors.New("目标操作系统和处理器架构不能为空")
	}

	projectDirectory := "golem-plugin-" + id
	projectInfo, err := os.Stat(projectDirectory)
	if err != nil {
		return "", fmt.Errorf("读取插件项目 %s：%w", projectDirectory, err)
	}
	if !projectInfo.IsDir() {
		return "", fmt.Errorf("%s 不是目录", projectDirectory)
	}
	if _, err := os.Stat(filepath.Join(projectDirectory, "go.mod")); err != nil {
		return "", fmt.Errorf("找不到插件模块 %s/go.mod：%w", projectDirectory, err)
	}

	if err := os.MkdirAll("plugins", 0o755); err != nil {
		return "", fmt.Errorf("创建插件输出目录：%w", err)
	}
	filename := "golem-plugin-" + id
	if targetOS == "windows" {
		filename += ".exe"
	}
	output := filepath.Join("plugins", filename)

	command := exec.Command("go", "-C", projectDirectory, "build", "-mod=readonly", "-trimpath", "-ldflags", "-w -s", "-o", filepath.Join("..", output), ".")
	command.Env = append(os.Environ(), "GOOS="+targetOS, "GOARCH="+targetArch)
	command.Stderr = stderr
	if err := command.Run(); err != nil {
		return "", fmt.Errorf("构建插件 %s（%s/%s）：%w", id, targetOS, targetArch, err)
	}
	return output, nil
}

// validatePluginID 检查插件 ID 是否安全且可用于 Go 模块路径
func validatePluginID(id string) error {
	if !pluginIDPattern.MatchString(id) {
		return errors.New("插件 ID 只能包含 1 至 64 个英文字母、数字、连字符或下划线")
	}
	if reservedIDPattern.MatchString(id) {
		return fmt.Errorf("%q 是保留名称，不能用作插件 ID", id)
	}
	return nil
}
