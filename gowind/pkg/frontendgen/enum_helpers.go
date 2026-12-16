package frontendgen

import (
	"strings"
)

// enum_helpers.go 生成 composable 文件尾部的枚举/布尔展示助手——admin 端
// api/composables/shared.ts 的同款形态,列表页 slot 与抽屉表单选项共用。
// 之前页面生成器引用 statusToName/enableBoolList 等符号,但 composable 从不
// 导出它们,产物一渲染就 ReferenceError;现在引用与声明由同一处驱动。

// enumHelperPlan 汇总一个服务需要的助手集合。
type enumHelperPlan struct {
	Enums []ParsedField // 有枚举值的枚举字段
	Bool  bool          // 存在布尔字段
}

func planEnumHelpers(fields []ParsedField) enumHelperPlan {
	var plan enumHelperPlan
	for i := range fields {
		f := &fields[i]
		if f.IsEnum && len(f.EnumValues) > 0 {
			plan.Enums = append(plan.Enums, *f)
		}
		if f.IsBoolean {
			plan.Bool = true
		}
	}
	return plan
}

// enumHelperImports 助手块需要的额外 import(空串表示无需)。
func enumHelperImports(plan enumHelperPlan, framework Framework) string {
	if len(plan.Enums) == 0 && !plan.Bool {
		return ""
	}
	if framework == FrameworkVueVben {
		return "import { computed } from 'vue';\nimport { $t } from '@vben/locales';\n"
	}
	return "import { computed } from \"vue\";\nimport { $t } from \"@go-wind/admin-element\";\n"
}

// enumHelperBlock 生成助手代码块(尾部,前带空行);无枚举无布尔时返回空串。
// variant:FrameworkVueElement → statusToType(EP tag type);
// FrameworkVueVben → statusToColor(ant tag color)。
func enumHelperBlock(plan enumHelperPlan, framework Framework) string {
	q := `"`
	if framework == FrameworkVueVben {
		q = `'`
	}

	var blocks []string

	for _, f := range plan.Enums {
		listVar := f.Name + "List"
		toName := f.Name + "ToName"
		union := make([]string, 0, len(f.EnumValues)+1)
		for _, v := range f.EnumValues {
			union = append(union, q+v+q)
		}
		union = append(union, "undefined")
		unionType := strings.Join(union, " | ")

		var items []string
		for _, v := range f.EnumValues {
			items = append(items, "  { value: "+q+v+q+", label: $t("+q+"enum."+f.Name+"."+v+q+") },")
		}

		var b strings.Builder
		b.WriteString("// " + f.Description + " 选项与展示助手(admin shared.ts 同款)\n")
		b.WriteString("export const " + listVar + " = computed(() => [\n")
		b.WriteString(strings.Join(items, "\n"))
		b.WriteString("\n]);\n\n")
		b.WriteString("export function " + toName + "(" + f.Name + ": " + unionType + ") {\n")
		b.WriteString("  const matchedItem = " + listVar + ".value.find((item) => item.value === " + f.Name + ");\n")
		b.WriteString("  return matchedItem ? matchedItem.label : \"\";\n")
		b.WriteString("}\n\n")

		if framework == FrameworkVueVben {
			// ant tag color:ON=success,其余 default。
			b.WriteString("export function " + f.Name + "ToColor(" + f.Name + ": " + unionType + "): 'default' | 'success' {\n")
			b.WriteString("  return " + f.Name + " === " + q + firstEnumOn(f) + q + " ? 'success' : 'default';\n")
			b.WriteString("}\n")
		} else {
			// EP tag type:ON=success,其余 info(effect="plain" 走柔化路径)。
			b.WriteString("export function " + f.Name + "ToType(" + f.Name + ": " + unionType + "): \"success\" | \"info\" {\n")
			b.WriteString("  return " + f.Name + " === " + q + firstEnumOn(f) + q + " ? \"success\" : \"info\";\n")
			b.WriteString("}\n")
		}
		blocks = append(blocks, b.String())
	}

	if plan.Bool {
		var b strings.Builder
		b.WriteString("// 启用/禁用布尔展示助手(admin shared.ts 同款)\n")
		b.WriteString("export const enableBoolList = computed(() => [\n")
		b.WriteString("  { value: true, label: $t(" + q + "enum.enable.true" + q + ") },\n")
		b.WriteString("  { value: false, label: $t(" + q + "enum.enable.false" + q + ") },\n")
		b.WriteString("]);\n\n")
		b.WriteString("export function enableBoolToName(enable: boolean | undefined) {\n")
		b.WriteString("  const matchedItem = enableBoolList.value.find((item) => item.value === enable);\n")
		b.WriteString("  return matchedItem ? matchedItem.label : \"\";\n")
		b.WriteString("}\n\n")
		if framework == FrameworkVueVben {
			b.WriteString("export function enableBoolToColor(enable: boolean | undefined): 'default' | 'success' {\n")
			b.WriteString("  return enable ? 'success' : 'default';\n")
			b.WriteString("}\n")
		} else {
			b.WriteString("export function enableBoolToType(enable: boolean | undefined): \"success\" | \"info\" {\n")
			b.WriteString("  return enable ? \"success\" : \"info\";\n")
			b.WriteString("}\n")
		}
		blocks = append(blocks, b.String())
	}

	if len(blocks) == 0 {
		return ""
	}
	return "\n// ==============================\n// 枚举/布尔展示助手\n// ==============================\n\n" + strings.Join(blocks, "\n")
}

// firstEnumOn 取枚举的"正向"值(语义色映射用):优先字面 ON,否则取首个枚举值。
func firstEnumOn(f ParsedField) string {
	for _, v := range f.EnumValues {
		if v == "ON" {
			return v
		}
	}
	if len(f.EnumValues) > 0 {
		return f.EnumValues[0]
	}
	return ""
}
