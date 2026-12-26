package frontendgen

import (
	"strings"
	"testing"
)

// TestRouterCodeEmitsLiveAuthority 三端路由产物对同一份 moduleConfig.Authority 必须
// 落成生效的 authority：父级与每个子路由各一条、码值完整。react 端曾把它写成注释掉的
// `// permission:`——@go-wind/admin-react 的路由过滤只读 meta.authority，注释不生效，
// 生成器每跑一次就再生一份三端分歧（react 全开放、element/vben 受限）。
func TestRouterCodeEmitsLiveAuthority(t *testing.T) {
	spec := loadTestSpec(t)
	moduleConfig := RouterModuleConfig{
		ModuleKey:         "permission",
		ModuleDisplayName: "权限管理",
		ServiceTags:       []string{"RoleService"},
		Authority:         []string{"sys:platform_admin", "sys:tenant_manager"},
	}
	services := filterByTags(ExtractServices(spec), moduleConfig.ServiceTags)
	if len(services) == 0 {
		t.Fatal("测试规格里应有 RoleService")
	}

	generated := map[string]string{
		string(FrameworkVueElement): elementRouterCode(services, moduleConfig),
		string(FrameworkVueVben):    vbenRouterCode(services, moduleConfig, goldenModulePathMap),
		string(FrameworkReactAntd):  reactRouterCode(services, moduleConfig),
	}
	for fw, code := range generated {
		if strings.Contains(code, "// permission:") {
			t.Errorf("%s: authority 被降级成注释掉的 permission，路由过滤读不到：\n%s", fw, code)
		}
		// 父级（6 空格缩进）与子路由（10 空格缩进）各一条生效的 authority
		for _, indent := range []string{"\n      authority: ", "\n          authority: "} {
			if !strings.Contains(code, indent) {
				t.Errorf("%s: 缺少缩进 %q 的 authority 行：\n%s", fw, strings.TrimSpace(indent), code)
			}
		}
		for _, code2 := range moduleConfig.Authority {
			if got := strings.Count(code, code2); got < 2 {
				t.Errorf("%s: 权限码 %s 应出现在父级与子路由共 2 处，实际 %d 处", fw, code2, got)
			}
		}
	}

	// 不配置 authority 时三端都不产出 authority 行
	none := moduleConfig
	none.Authority = nil
	for fw, code := range map[string]string{
		string(FrameworkVueElement): elementRouterCode(services, none),
		string(FrameworkVueVben):    vbenRouterCode(services, none, goldenModulePathMap),
		string(FrameworkReactAntd):  reactRouterCode(services, none),
	} {
		if strings.Contains(code, "authority") || strings.Contains(code, "// permission:") {
			t.Errorf("%s: 未配置 authority 却产出了权限行：\n%s", fw, code)
		}
	}
}
