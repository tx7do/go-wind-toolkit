package project

import (
	"os"
	"path/filepath"
	"testing"
)

// TestGetGoModProjectRoot 自目录向上找 go.mod 所在根;沿途无 go.mod 时落到盘根。
func TestGetGoModProjectRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "app", "svc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module scratch.local\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := getGoModProjectRoot(filepath.Join(root, "app", "svc")); got != root {
		t.Errorf("子目录应回溯到 go.mod 根: got %q, want %q", got, root)
	}
	if got := getGoModProjectRoot(root); got != root {
		t.Errorf("根目录本身即结果: got %q, want %q", got, root)
	}
	// 无 go.mod 的独立目录一路向上,最终返回顶层(filepath.Dir 触底)
	lonely := filepath.Join(root, "nomod", "deep")
	if err := os.MkdirAll(lonely, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := getGoModProjectRoot(lonely); got != root {
		t.Errorf("无 go.mod 应触底到目录树顶层之下界: got %q, want %q", got, root)
	}
}

// TestGoModIsNotExistIn 存在性判定(负向命名:不存在=true)。
func TestGoModIsNotExistIn(t *testing.T) {
	with := t.TempDir()
	if err := os.WriteFile(filepath.Join(with, "go.mod"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if goModIsNotExistIn(with) {
		t.Error("含 go.mod 的目录应返回 false")
	}
	if !goModIsNotExistIn(t.TempDir()) {
		t.Error("空目录应返回 true")
	}
}

// TestIsDirExists baseDir/name 存在性探测。
func TestIsDirExists(t *testing.T) {
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "proj"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !isDirExists(base, "proj") {
		t.Error("已存在目录应返回 true")
	}
	if isDirExists(base, "missing") {
		t.Error("不存在目录应返回 false")
	}
}

// TestProcessProjectParams 项目名/工作目录拆分:普通相对名、嵌套路径、
// ~/ 展开(条件编译规避:home 目录展开仅在 err==nil 时生效,Windows CI
// 恒有 home,可直接断言)。
func TestProcessProjectParams(t *testing.T) {
	t.Run("bare name", func(t *testing.T) {
		name, dir := processProjectParams("wind-admin")
		if name != "wind-admin" {
			t.Errorf("name = %q", name)
		}
		if !filepath.IsAbs(dir) {
			t.Errorf("dir 应归一为绝对路径: %q", dir)
		}
	})

	t.Run("nested path", func(t *testing.T) {
		name, dir := processProjectParams("apps/wind-admin")
		if name != "wind-admin" {
			t.Errorf("nested name = %q", name)
		}
		if filepath.Base(dir) != "apps" {
			t.Errorf("nested dir base = %q, 期望 apps", filepath.Base(dir))
		}
	})

	t.Run("home expansion", func(t *testing.T) {
		home, err := os.UserHomeDir()
		if err != nil {
			t.Skip("无用户主目录,跳过 ~/ 展开")
		}
		name, dir := processProjectParams("~/wind-admin")
		if name != "wind-admin" {
			t.Errorf("home name = %q", name)
		}
		if dir != home {
			t.Errorf("home dir = %q, 期望 %q", dir, home)
		}
	})
}
