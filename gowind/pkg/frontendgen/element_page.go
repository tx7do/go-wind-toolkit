package frontendgen

import (
	"sort"
	"strings"
)

// ==============================
// 字段推断辅助（element）
// ==============================

// elementFormType 表单组件推断
type elementFormType struct {
	typeName  string
	component string
	attrs     string
}

func elementGetFieldFormType(field *ParsedField) elementFormType {
	lower := strings.ToLower(field.Name)
	if field.IsBoolean {
		return elementFormType{typeName: "switch", component: "ElSwitch", attrs: ""}
	}
	if field.IsEnum && len(field.EnumValues) > 0 {
		if len(field.EnumValues) <= 3 {
			return elementFormType{typeName: "radio", component: "ElRadioGroup", attrs: ""}
		}
		return elementFormType{
			typeName:  "select",
			component: "ElSelect",
			attrs:     "\n          <ElOption v-for=\"item in " + elementEnumListVar(field) + "\" :key=\"item.value\" :label=\"item.label\" :value=\"item.value\" />",
		}
	}
	if field.IsInteger && strings.Contains(lower, "sort") {
		return elementFormType{
			typeName:  "input-number",
			component: "ElInputNumber",
			attrs:     "          :min=\"1\"\n          style=\"width: 100%\"",
		}
	}
	if field.IsDate {
		return elementFormType{
			typeName:  "date-picker",
			component: "ElDatePicker",
			attrs:     "          type=\"datetime\"\n          style=\"width: 100%\"",
		}
	}
	if field.IsArray {
		return elementFormType{typeName: "input", component: "ElInput", attrs: ""}
	}
	if strings.Contains(lower, "description") || strings.Contains(lower, "remark") {
		return elementFormType{
			typeName:  "textarea",
			component: "ElInput",
			attrs:     "          type=\"textarea\"\n          :rows=\"3\"",
		}
	}
	return elementFormType{typeName: "input", component: "ElInput", attrs: ""}
}

// elementEnumListVar 枚举字段在抽屉 <script setup> 里的选项常量名。
// 模板里的 v-for 与脚本里的声明必须共用这个函数,否则又会引用一个没人声明的标识符。
func elementEnumListVar(field *ParsedField) string {
	return field.Name + "List"
}

// isElementStatusEnum 判定枚举列是否走 statusToColor/statusToName 的标签渲染。
// 这两个函数由目标工程的 @/api/composables 提供,只承载 status 语义;
// 拿去渲染 requestMethod 之类的枚举,既 import 不到也译不出名字。
func isElementStatusEnum(field *ParsedField) bool {
	return field.IsEnum && len(field.EnumValues) > 0 && field.Name == "status"
}

var elementSearchSkipFields = map[string]bool{
	"id": true, "description": true, "remark": true, "sortOrder": true,
	"isDefault": true, "isEnabled": true,
}

func elementSearchFields(fields []ParsedField) []ParsedField {
	var out []ParsedField
	for i := range fields {
		f := &fields[i]
		if !elementSearchSkipFields[f.Name] && !f.IsArray && !f.IsDate {
			out = append(out, *f)
		}
	}
	return out
}

func elementTableFields(fields []ParsedField) []ParsedField {
	var out []ParsedField
	for i := range fields {
		f := &fields[i]
		if f.Name != "id" && !f.IsArray {
			out = append(out, *f)
		}
	}
	return out
}

// ==============================
// 列表页 index.vue
// ==============================

// elementPageCode 生成 ProPage 列表页（对应 TS 版 page-template.ts generatePageCode）
func elementPageCode(service *ParsedService, serviceName, modulePath string) string {
	modelPascal := toPascalCase(service.ModelName)
	i18nModuleKey := "pages." + toCamelCase(service.ModelName)

	crudPaths := GetCrudPaths(service)
	hasList := crudPaths.List != nil
	hasDelete := crudPaths.Delete != nil
	hasCreate := crudPaths.Create != nil
	hasUpdate := crudPaths.Update != nil
	// 只读服务(无 Create/Update)没有编辑抽屉:页面不引 Drawer、不挂
	// add/edit 处理,操作列去掉编辑钮。
	hasDrawer := hasCreate || hasUpdate
	if !hasList {
		return "// " + service.TagName + " 没有 List 操作，无法生成列表页面"
	}

	_ = serviceName
	_ = modulePath

	searchFields := elementSearchFields(service.Fields)
	tableFields := elementTableFields(service.Fields)

	// 搜索字段配置
	var searchFieldsCode []string
	for i := range searchFields {
		f := &searchFields[i]
		searchFieldsCode = append(searchFieldsCode,
			"      {\n"+
				"        type: \"input\",\n"+
				"        label: $t(\""+i18nModuleKey+"."+f.Name+"\"),\n"+
				"        field: \""+f.Name+"\",\n"+
				"        attrs: { placeholder: $t(\"common.placeholder.input\"), clearable: true },\n"+
				"      },")
	}

	// 表格列配置
	var columnCodes []string
	columnCodes = append(columnCodes, `      { type: "index", label: $t("common.table.seq"), width: 60 },`)

	for i := range tableFields {
		field := &tableFields[i]
		lower := strings.ToLower(field.Name)

		var col string
		if len(columnCodes) == 1 {
			// 第一个字段固定在左侧
			col = "      {\n" +
				"        prop: \"" + field.Name + "\",\n" +
				"        label: $t(\"" + i18nModuleKey + "." + field.Name + "\"),\n" +
				"        minWidth: 120,\n" +
				"        fixed: \"left\",\n" +
				"      },"
		} else if field.IsBoolean || isElementStatusEnum(field) {
			col = "      {\n" +
				"        prop: \"" + field.Name + "\",\n" +
				"        label: $t(\"" + i18nModuleKey + "." + field.Name + "\"),\n" +
				"        width: 100,\n" +
				"        slotName: \"" + field.Name + "\",\n" +
				"      },"
		} else if field.IsDate {
			col = "      {\n" +
				"        prop: \"" + field.Name + "\",\n" +
				"        label: $t(\"" + i18nModuleKey + "." + field.Name + "\"),\n" +
				"        minWidth: 160,\n" +
				"        cellType: \"date\",\n" +
				"        dateFormat: \"YYYY-MM-DD HH:mm:ss\",\n" +
				"      },"
		} else if field.IsInteger && strings.Contains(lower, "sort") {
			col = "      {\n" +
				"        prop: \"" + field.Name + "\",\n" +
				"        label: $t(\"common.table.sortOrder\"),\n" +
				"        width: 100,\n" +
				"        align: \"right\",\n" +
				"      },"
		} else {
			col = "      {\n" +
				"        prop: \"" + field.Name + "\",\n" +
				"        label: $t(\"" + i18nModuleKey + "." + field.Name + "\"),\n" +
				"        minWidth: 120,\n" +
				"      },"
		}
		columnCodes = append(columnCodes, col)
	}

	// 操作列:编辑钮只在有编辑抽屉时出现,删除钮只在有 Delete 时出现;
	// 两者皆无(纯 List/Get)则整个操作列省略。
	var actionButtons []string
	if hasDrawer {
		actionButtons = append(actionButtons,
			`          { name: "edit", label: $t("common.button.edit"), icon: "lucide:pen-line" },`)
	}
	if hasDelete {
		actionButtons = append(actionButtons,
			`          { name: "delete", label: $t("common.button.delete"), icon: "lucide:trash-2", attrs: { type: "danger" } },`)
	}
	if len(actionButtons) > 0 {
		columnCodes = append(columnCodes, `      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 150,
        cellType: "tool",
        buttons: [
` + strings.Join(actionButtons, "\n") + `
        ],
      },`)
	}

	// 模板中的 slot 定义。slot 与 import 必须同源:模板引用了谁,脚本就得导入谁,
	// 反之导入没被用到的符号也是多余的。
	var slotCodes []string
	hasBoolSlot, hasStatusSlot := false, false
	for i := range tableFields {
		field := &tableFields[i]
		if field.IsBoolean {
			hasBoolSlot = true
			slotCodes = append(slotCodes,
				"      <!-- "+field.Description+" -->\n"+
					"      <template #"+field.Name+"=\"scope: any\">\n"+
					"        <ElTag size=\"small\" :type=\"enableBoolToType(scope.row."+field.Name+")\" effect=\"plain\">\n"+
					"          {{ enableBoolToName(scope.row."+field.Name+") }}\n"+
					"        </ElTag>\n"+
					"      </template>")
		} else if isElementStatusEnum(field) {
			hasStatusSlot = true
			slotCodes = append(slotCodes,
				"      <!-- "+field.Description+" -->\n"+
					"      <template #"+field.Name+"=\"scope: any\">\n"+
					"        <ElTag size=\"small\" :type=\"statusToType(scope.row."+field.Name+")\" effect=\"plain\" round>\n"+
					"          {{ statusToName(scope.row."+field.Name+") }}\n"+
					"        </ElTag>\n"+
					"      </template>")
		}
	}

	// composable imports
	var composableImports []string
	if hasBoolSlot {
		composableImports = append(composableImports, "enableBoolToName", "enableBoolToType")
	}
	if hasList {
		composableImports = append(composableImports, "fetchList"+modelPascal+"s")
	}
	if hasDelete {
		composableImports = append(composableImports, "useDelete"+modelPascal)
	}
	if hasStatusSlot {
		composableImports = append(composableImports, "statusToName", "statusToType")
	}

	deleteLine := ""
	if hasDelete {
		deleteLine = "const { mutateAsync: delete" + modelPascal + " } = useDelete" + modelPascal + "();\n"
	}
	deleteAction := ""
	if hasDelete {
		deleteAction = "\n    deleteAction: async (ids: string) => {\n" +
			"      await delete" + modelPascal + "({ id: ids as any });\n" +
			"    },"
	}

	// ElTag 只在真的有标签 slot 时才导入
	tagImport := ""
	if hasBoolSlot || hasStatusSlot {
		tagImport = "import { ElTag } from \"element-plus\";\n"
	}

	// 抽屉装配(模板/导入/handlers)只在有编辑抽屉时出现
	pageEvents := ""
	drawerTemplate := ""
	drawerImport := ""
	drawerRefLine := ""
	drawerHandlers := ""
	toolbarRight := ""
	if hasDrawer {
		pageEvents = ` @add="handleAdd" @edit="handleEdit"`
		drawerTemplate = "\n    <!-- 新增/编辑抽屉 -->\n    <" + modelPascal + "Drawer ref=\"drawerRef\" @success=\"handleSuccess\" />\n"
		drawerImport = "import " + modelPascal + "Drawer from \"./" + service.KebabName + "-drawer.vue\";\n"
		drawerRefLine = "\nconst drawerRef = ref();"
		drawerHandlers = `
function handleAdd() {
  drawerRef.value?.open();
}

function handleEdit(row: any) {
  drawerRef.value?.open(row);
}

function handleSuccess() {
  pageRef.value?.refresh();
}
`
		toolbarRight = `    toolbarRight: ["add"],`
	}

	var sb strings.Builder
	sb.WriteString(`<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig"` + pageEvents + `>
` + strings.Join(slotCodes, "\n\n") + `
    </ProPage>
` + drawerTemplate + `  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
` + tagImport + `
import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
` + drawerImport + `
import {
  ` + strings.Join(composableImports, ",\n  ") + `,
} from "@/api/composables/` + service.KebabName + `";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";
` + deleteLine + `
const pageRef = ref();` + drawerRefLine + `

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
` + strings.Join(searchFieldsCode, "\n") + `
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchList` + modelPascal + `s(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },` + deleteAction + `
    toolbar: [],
` + toolbarRight + `
    defaultToolbar: ["refresh", "filter"],
    tableAttrs: { border: true, stripe: false },
    columns: [
` + strings.Join(columnCodes, "\n") + `
    ],
  },
}));
` + drawerHandlers + `</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  flex-shrink: 0;
}
</style>
`)

	return sb.String()
}

// ==============================
// 编辑抽屉 drawer.vue
// ==============================

// elementDrawerCode 生成 ProModal(drawer 形态)+ useDrawerForm 编辑抽屉——
// admin 端 dict-type-drawer.vue 同款:状态机/关闭守卫/提交反馈都交给
// useDrawerForm,页面只声明 defaults、表单项与编辑回填。
func elementDrawerCode(service *ParsedService) string {
	modelCamel := toCamelCase(service.ModelName)
	modelPascal := toPascalCase(service.ModelName)
	i18nModuleKey := "pages." + modelCamel

	crudPaths := GetCrudPaths(service)
	hasCreate := crudPaths.Create != nil
	hasUpdate := crudPaths.Update != nil

	// 表单字段（排除系统字段和ID）
	var formFields []ParsedField
	for i := range service.Fields {
		f := &service.Fields[i]
		if f.Name != "id" && !f.IsDate {
			formFields = append(formFields, *f)
		}
	}

	// 表单项模板代码。枚举/布尔的选项列表统一引用 composable 导出的
	// <name>List / enableBoolList(与列表页同源),不再本地硬编码。
	var formItemCodes []string
	usesEnumLists := map[string]bool{}
	for i := range formFields {
		f := &formFields[i]
		formType := elementGetFieldFormType(f)
		label := "$t('" + i18nModuleKey + "." + f.Name + "')"
		prop := "prop=\"" + f.Name + "\""

		switch {
		case f.IsBoolean:
			usesEnumLists["enableBoolList"] = true
			formItemCodes = append(formItemCodes,
				"      <ElFormItem :label=\""+label+"\" "+prop+">\n"+
					"        <ElRadioGroup v-model=\"drawer.formData."+f.Name+"\">\n"+
					"          <ElRadioButton\n"+
					"            v-for=\"item in enableBoolList\"\n"+
					"            :key=\"String(item.value)\"\n"+
					"            :value=\"item.value\"\n"+
					"          >\n"+
					"            {{ item.label }}\n"+
					"          </ElRadioButton>\n"+
					"        </ElRadioGroup>\n"+
					"      </ElFormItem>")
		case f.IsEnum && len(f.EnumValues) > 0 && len(f.EnumValues) <= 3:
			listVar := elementEnumListVar(f)
			usesEnumLists[listVar] = true
			formItemCodes = append(formItemCodes,
				"      <ElFormItem :label=\""+label+"\" "+prop+">\n"+
					"        <ElRadioGroup v-model=\"drawer.formData."+f.Name+"\">\n"+
					"          <ElRadioButton\n"+
					"            v-for=\"item in "+listVar+"\"\n"+
					"            :key=\"String(item.value)\"\n"+
					"            :value=\"item.value\"\n"+
					"          >\n"+
					"            {{ item.label }}\n"+
					"          </ElRadioButton>\n"+
					"        </ElRadioGroup>\n"+
					"      </ElFormItem>")
		case f.IsEnum && len(f.EnumValues) > 0:
			listVar := elementEnumListVar(f)
			usesEnumLists[listVar] = true
			formItemCodes = append(formItemCodes,
				"      <ElFormItem :label=\""+label+"\" "+prop+">\n"+
					"        <ElSelect\n"+
					"          v-model=\"drawer.formData."+f.Name+"\"\n"+
					"          :placeholder=\"$t('common.placeholder.select')\"\n"+
					"          style=\"width: 100%\"\n"+
					"        >\n"+
					"          <ElOption\n"+
					"            v-for=\"item in "+listVar+"\"\n"+
					"            :key=\"String(item.value)\"\n"+
					"            :label=\"item.label\"\n"+
					"            :value=\"item.value\"\n"+
					"          />\n"+
					"        </ElSelect>\n"+
					"      </ElFormItem>")
		case formType.typeName == "input-number":
			formItemCodes = append(formItemCodes,
				"      <ElFormItem :label=\""+label+"\" "+prop+">\n"+
					"        <ElInputNumber\n"+
					"          v-model=\"drawer.formData."+f.Name+"\"\n"+
					"          :min=\"1\"\n"+
					"          style=\"width: 100%\"\n"+
					"        />\n"+
					"      </ElFormItem>")
		default:
			attrsLine := ""
			if formType.attrs != "" {
				attrsLine = formType.attrs + "\n"
			}
			clearable := ""
			if formType.typeName != "textarea" {
				clearable = "clearable"
			}
			formItemCodes = append(formItemCodes,
				"      <ElFormItem :label=\""+label+"\" "+prop+">\n"+
					"        <"+formType.component+"\n"+
					"          v-model=\"drawer.formData."+f.Name+"\"\n"+
					attrsLine+
					"          :placeholder=\"$t('common.placeholder.input')\"\n"+
					"          "+clearable+"\n"+
					"        />\n"+
					"      </ElFormItem>")
		}
	}

	// formData 默认值(useDrawerForm 的 defaults)。枚举取首个正向值,
	// 编辑回填与 defaults 同键,保证声明字段完整覆盖。
	var formDataDefaults []string
	for i := range formFields {
		f := &formFields[i]
		switch {
		case f.IsBoolean:
			dv := "false"
			if f.Name == "isEnabled" || f.Name == "isDefault" {
				dv = "true"
			}
			formDataDefaults = append(formDataDefaults, "    "+f.Name+": "+dv+",")
		case f.IsEnum && len(f.EnumValues) > 0:
			formDataDefaults = append(formDataDefaults, "    "+f.Name+": \""+firstEnumOn(*f)+"\",")
		case f.IsInteger:
			formDataDefaults = append(formDataDefaults, "    "+f.Name+": 1,")
		case f.IsArray:
			formDataDefaults = append(formDataDefaults, "    "+f.Name+": [] as any[],")
		default:
			formDataDefaults = append(formDataDefaults, "    "+f.Name+": \"\",")
		}
	}

	// formRules(必填触发时机按控件类型:input/number blur,radio/select change)
	var formRulesCode []string
	for i := range formFields {
		f := &formFields[i]
		if f.IsBoolean || f.Name == "sortOrder" || f.Name == "description" || f.Name == "remark" {
			continue
		}
		trigger := "blur"
		if f.IsEnum {
			trigger = "change"
		}
		formRulesCode = append(formRulesCode,
			"  "+f.Name+": [{ required: true, message: $t(\"common.validation.required\"), trigger: \""+trigger+"\" }],")
	}

	// 编辑回填:显式逐字段赋值,只回填 defaults 声明的字段,避免把
	// id/createdAt/tenantName 等不可变字段灌进提交载荷。
	var backfillCode []string
	for i := range formFields {
		f := &formFields[i]
		dv := "\"\""
		switch {
		case f.IsBoolean:
			dv = "false"
			if f.Name == "isEnabled" || f.Name == "isDefault" {
				dv = "true"
			}
		case f.IsEnum && len(f.EnumValues) > 0:
			dv = "\"" + firstEnumOn(*f) + "\""
		case f.IsInteger:
			dv = "1"
		case f.IsArray:
			dv = "[]"
		}
		backfillCode = append(backfillCode, "    drawer.formData."+f.Name+" = row."+f.Name+" ?? "+dv+";")
	}

	// composable imports:mutate hooks + 引用到的选项列表
	var composableImports []string
	if hasCreate {
		composableImports = append(composableImports, "useCreate"+modelPascal)
	}
	if hasUpdate {
		composableImports = append(composableImports, "useUpdate"+modelPascal)
	}
	for listVar := range usesEnumLists {
		composableImports = append(composableImports, listVar)
	}
	sort.Strings(composableImports)

	// 只读服务(仅 List/Get)既没有 Create 也没有 Update,只剩选项列表时仍需
	// 引用;三者全空才省略整条 import。
	composableImportBlock := ""
	if len(composableImports) > 0 {
		composableImportBlock = "import {\n  " + strings.Join(composableImports, ",\n  ") + ",\n} from \"@/api/composables/" + service.KebabName + "\";\n"
	}
	createLine := ""
	if hasCreate {
		createLine = "const { mutateAsync: create" + modelPascal + " } = useCreate" + modelPascal + "();"
	}
	updateLine := ""
	if hasUpdate {
		updateLine = "const { mutateAsync: update" + modelPascal + " } = useUpdate" + modelPascal + "();"
	}

	// useDrawerForm 的 createFn/updateFn 按服务能力条件发射——纯 List/Get 服务
	// (如日志审计)没有 Create/Update,无条件发射会引用未声明的标识符
	// (TS2304,由 scratch 宿主 vue-tsc 验证抓出)。
	var crudFnLines []string
	if hasCreate {
		crudFnLines = append(crudFnLines, "  createFn: create"+modelPascal+",")
	}
	if hasUpdate {
		crudFnLines = append(crudFnLines, "  updateFn: (id, values) => update"+modelPascal+"({ id, values }),")
	}
	crudFnBlock := strings.Join(crudFnLines, "\n")

	var sb strings.Builder
	sb.WriteString(`<template>
  <ProModal
    v-model:visible="drawer.visible.value"
    :close-guard="drawer.closeGuard"
    :title="drawer.title.value"
    :config="{
      component: 'drawer',
      drawer: { size: drawer.drawerWidth },
    }"
  >
    <ElForm
      ref="formRef"
      :model="drawer.formData"
      :rules="formRules"
      label-width="120px"
      class="drawer-form"
    >
` + strings.Join(formItemCodes, "\n\n") + `
    </ElForm>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="drawer.guard.requestClose(drawer.close)">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton
          type="primary"
          :loading="drawer.submitLoading.value"
          @click="drawer.handleSubmit(formRef, () => emit('success'))"
        >
          {{ $t("common.button.confirm") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { ref } from "vue";

import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerForm } from "@/components/Pro/composables/useDrawerForm";
` + composableImportBlock + `import { $t } from "@go-wind/admin-element";

const emit = defineEmits<{
  success: [];
}>();
` + createLine + "\n" + updateLine + `

const formRef = ref();

const drawer = useDrawerForm({
  moduleKey: "` + i18nModuleKey + `.moduleName",
  defaults: {
` + strings.Join(formDataDefaults, "\n") + `
  },
` + crudFnBlock + `
});

// 表单验证规则
const formRules = {
` + strings.Join(formRulesCode, "\n") + `
};

// 包装 open:编辑模式下显式回填表单声明字段(避免 useDrawerForm 默认不回填
// 导致编辑态空白;也避免把 id/createdAt 等不可变字段拷进 formData)
function open(data?: { create?: boolean; row?: any }) {
  drawer.open(data, (row: any) => {
    if (!row) return;
` + strings.Join(backfillCode, "\n") + `
  });
}

// 暴露方法
defineExpose({ open });
</script>

<style lang="scss" scoped>
.drawer-form {
  padding-right: 12px;
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
`)

	return sb.String()
}
