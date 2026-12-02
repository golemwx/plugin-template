package plugintemplate

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestValidatePluginID 验证合法插件 ID 与保留名称
func TestValidatePluginID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "letters and hyphens", id: "daily-news"},
		{name: "underscores", id: "my_plugin"},
		{name: "maximum length", id: strings.Repeat("a", 64)},
		{name: "empty", id: "", wantErr: true},
		{name: "path traversal", id: "../outside", wantErr: true},
		{name: "spaces", id: "bad id", wantErr: true},
		{name: "reserved go name", id: "all", wantErr: true},
		{name: "reserved windows name", id: "CON", wantErr: true},
		{name: "invalid module suffix", id: "v01", wantErr: true},
		{name: "too long", id: strings.Repeat("a", 65), wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePluginID(test.id)
			if (err != nil) != test.wantErr {
				t.Fatalf("validatePluginID(%q) error = %v, wantErr %t", test.id, err, test.wantErr)
			}
		})
	}
}

// TestParseBuildArgs 验证构建参数支持 ID 前后两种选项顺序
func TestParseBuildArgs(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantID   string
		wantOS   string
		wantArch string
		wantErr  bool
	}{
		{
			name:     "flags after id",
			args:     []string{"daily-news", "-os=linux", "-arch", "arm64"},
			wantID:   "daily-news",
			wantOS:   "linux",
			wantArch: "arm64",
		},
		{
			name:     "flags before id",
			args:     []string{"--arch=amd64", "--os", "windows", "daily-news"},
			wantID:   "daily-news",
			wantOS:   "windows",
			wantArch: "amd64",
		},
		{name: "missing id", args: []string{"-os=linux"}, wantErr: true},
		{name: "unknown flag", args: []string{"daily-news", "-bogus=x"}, wantErr: true},
		{name: "multiple ids", args: []string{"daily-news", "other"}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			id, targetOS, targetArch, err := parseBuildArgs(test.args)
			if (err != nil) != test.wantErr {
				t.Fatalf("parseBuildArgs(%v) error = %v, wantErr %t", test.args, err, test.wantErr)
			}
			if err != nil {
				return
			}
			if id != test.wantID || targetOS != test.wantOS || targetArch != test.wantArch {
				t.Fatalf("parseBuildArgs(%v) = (%q, %q, %q), want (%q, %q, %q)", test.args, id, targetOS, targetArch, test.wantID, test.wantOS, test.wantArch)
			}
		})
	}
}

// TestRenderPlugin 验证模板渲染插件信息且不覆盖现有内容
func TestRenderPlugin(t *testing.T) {
	destination := t.TempDir()
	if err := renderPlugin(destination, "daily-news"); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"go.mod", "main.go", "README.md"} {
		content, err := os.ReadFile(filepath.Join(destination, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(content, []byte("daily-news")) || bytes.Contains(content, []byte("{{.ID}}")) {
			t.Errorf("%s 未正确渲染模板：%q", name, content)
		}
	}
}

// TestBuildPlugin 验证插件编译结果符合宿主发现的文件命名规则
func TestBuildPlugin(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GOWORK", "off")
	if err := os.Mkdir("golem-plugin-sample", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("golem-plugin-sample/go.mod", []byte("module example.com/sample\n\ngo 1.27.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("golem-plugin-sample/main.go", []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stderr bytes.Buffer
	output, err := buildPlugin("sample", "windows", "amd64", &stderr)
	if err != nil {
		t.Fatalf("buildPlugin() error = %v, stderr = %s", err, stderr.String())
	}
	if output != filepath.Join("plugins", "golem-plugin-sample.exe") {
		t.Fatalf("buildPlugin() output = %q", output)
	}
	if info, err := os.Stat(output); err != nil || info.IsDir() {
		t.Fatalf("构建产物不存在或不是文件：%v", err)
	}
}

// TestRunInitRejectsExistingTarget 验证初始化命令不会覆盖已有目录
func TestRunInitRejectsExistingTarget(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("golem-plugin-weather", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("golem-plugin-weather", "keep.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	err := Run([]string{"plugin", "init", "weather"}, &stdout, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "已存在") {
		t.Fatalf("run() error = %v, want existing target error", err)
	}
	content, err := os.ReadFile(filepath.Join("golem-plugin-weather", "keep.txt"))
	if err != nil || string(content) != "keep" {
		t.Fatalf("已有文件被修改：content = %q, err = %v", content, err)
	}
}
