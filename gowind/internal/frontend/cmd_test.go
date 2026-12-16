package frontend

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindOpenAPIFiles(t *testing.T) {
	root := t.TempDir()
	write := func(rel string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("openapi: 3.0.3"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("cmd/server/assets/openapi.yaml")
	write("openapi.yml")
	write("sub/OpenAPI.YAML") // 大小写不敏感
	write("other.txt")        // 非目标文件
	if err := os.MkdirAll(filepath.Join(root, "node_modules", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join("node_modules", "openapi.yaml")) // 应被跳过

	files, err := findOpenAPIFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 3 {
		t.Fatalf("应命中 3 个(忽略 node_modules 与大小写),得到 %v", files)
	}

	if _, err := findOpenAPIFiles(filepath.Join(root, "missing-dir")); err != nil {
		t.Fatalf("不存在的根目录不应报错(WalkDir 容错): %v", err)
	}
}

func TestExpandErrorI18N(t *testing.T) {
	dir := t.TempDir()
	write := func(name string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	a := write("user_errors_i18n.zh.json")
	b := write("role_errors_i18n.en.json")
	other := write("unrelated.json")

	files := expandErrorI18N([]string{dir, a, other, filepath.Join(dir, "missing.json")})
	if len(files) != 4 { // 目录展开 2 个 + 显式文件 a 与 other 原样保留(重复项由合并阶段先到先得)
		t.Fatalf("目录应展开词表、显式文件原样保留: %v", files)
	}
	has := func(want string) bool {
		for _, f := range files {
			if f == want {
				return true
			}
		}
		return false
	}
	if !has(a) || !has(b) || !has(other) {
		t.Fatalf("展开结果缺项: %v", files)
	}
}

// TestParseModulePathMap JSON 对象直传与 @文件 两种形态;非法 JSON 报错。
func TestParseModulePathMap(t *testing.T) {
	if m, err := parseModulePathMap(""); err != nil || m != nil {
		t.Errorf("空参数应返回 nil,nil: %v %v", m, err)
	}
	m, err := parseModulePathMap(`{"role":"permission/role"}`)
	if err != nil || m["role"] != "permission/role" {
		t.Errorf("JSON 直传解析失败: %v %v", m, err)
	}

	f := filepath.Join(t.TempDir(), "map.json")
	if err := os.WriteFile(f, []byte(`{"role":"permission/role"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err = parseModulePathMap("@" + f)
	if err != nil || m["role"] != "permission/role" {
		t.Errorf("@文件解析失败: %v %v", m, err)
	}

	if _, err := parseModulePathMap(`not-json`); err == nil {
		t.Error("非法 JSON 应报错")
	}
	if _, err := parseModulePathMap("@/nonexistent/no-such-file.json"); err == nil {
		t.Error("@缺失文件应报错")
	}
}

// TestParseRouterModules auto/空→自动检测(nil);JSON 数组→配置;
// 非法 JSON 报错。
func TestParseRouterModules(t *testing.T) {
	for _, raw := range []string{"", "auto"} {
		mods, err := parseRouterModules(raw)
		if err != nil || mods != nil {
			t.Errorf("raw=%q 应返回 nil,nil: %v %v", raw, mods, err)
		}
	}
	mods, err := parseRouterModules(`[{"moduleKey":"permission","moduleDisplayName":"权限管理","serviceTags":["RoleService"]}]`)
	if err != nil || len(mods) != 1 || mods[0].ModuleKey != "permission" {
		t.Errorf("JSON 数组解析失败: %v %v", mods, err)
	}
	if _, err := parseRouterModules(`{"not":"array"}`); err == nil {
		t.Error("对象形态应报错(需要数组)")
	}
}

// TestReadJSONArg 非 @ 前缀原样返回,@前缀读文件。
func TestReadJSONArg(t *testing.T) {
	if got, _ := readJSONArg(`{"a":1}`, "--flag"); got != `{"a":1}` {
		t.Errorf("直传应原样返回: %q", got)
	}
	f := filepath.Join(t.TempDir(), "arg.json")
	if err := os.WriteFile(f, []byte(`{"b":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, _ := readJSONArg("@"+f, "--flag"); got != `{"b":2}` {
		t.Errorf("@文件应读出内容: %q", got)
	}
	if _, err := readJSONArg("@/nonexistent/x.json", "--flag"); err == nil {
		t.Error("@缺失文件应报错")
	}
}
