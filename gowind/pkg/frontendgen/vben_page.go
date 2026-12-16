package frontendgen

import (
	"sort"
	"strings"
)

// ==============================
// 字段筛选/推断辅助（vben）
// ==============================

var vbenSearchSkipFields = map[string]bool{
	"id": true, "description": true, "remark": true, "sortOrder": true,
	"isDefault": true, "isEnabled": true, "createdAt": true, "updatedAt": true,
}

// vbenSearchFormFields 搜索表单字段（排除不适合搜索的字段）
func vbenSearchFormFields(fields []ParsedField) []ParsedField {
	var out []ParsedField
	for i := range fields {
		f := &fields[i]
		if !vbenSearchSkipFields[f.Name] && !f.IsArray && !f.IsDate && !f.IsBoolean {
			out = append(out, *f)
		}
	}
	return out
}

// vbenTableFields 表格展示字段（排除 id、数组类型）
func vbenTableFields(fields []ParsedField) []ParsedField {
	var out []ParsedField
	for i := range fields {
		f := &fields[i]
		if f.Name != "id" && !f.IsArray {
			out = append(out, *f)
		}
	}
	return out
}

// vbenFormFields 表单编辑字段（排除 id、系统时间字段与日期字段）
func vbenFormFields(fields []ParsedField) []ParsedField {
	var out []ParsedField
	for i := range fields {
		f := &fields[i]
		if f.Name != "id" && f.Name != "createdAt" && f.Name != "updatedAt" && !f.IsDate {
			out = append(out, *f)
		}
	}
	return out
}

func isStatusField(field *ParsedField) bool {
	return field.IsEnum && strings.Contains(strings.ToLower(field.Name), "status")
}

func anyStatusField(fields []ParsedField) bool {
	for i := range fields {
		if isStatusField(&fields[i]) {
			return true
		}
	}
	return false
}

func anyBoolField(fields []ParsedField) bool {
	for i := range fields {
		if fields[i].IsBoolean {
			return true
		}
	}
	return false
}

// ==============================
// 列表页 index.vue
// ==============================

// vbenPageCode 生成 VxeGrid 列表页（对应 TS 版 page-template.ts generateVbenPageCode）
func vbenPageCode(service *ParsedService, serviceName, modulePath string) string {
	modelPascal := toPascalCase(service.ModelName)
	modelCamel := toCamelCase(service.ModelName)
	fileName := service.KebabName
	prefix := service.TypePrefix

	crudPaths := GetCrudPaths(service)
	hasList := crudPaths.List != nil
	hasDelete := crudPaths.Delete != nil
	hasCreate := crudPaths.Create != nil
	hasUpdate := crudPaths.Update != nil
	// 只读服务(无 Create/Update)没有编辑抽屉:页面不引 Drawer、不挂
	// 创建/编辑入口,操作列描述符按剩余动作生成。
	hasDrawer := hasCreate || hasUpdate
	if !hasList {
		return "<!-- " + service.TagName + " 没有 List 操作，无法生成列表页面 -->"
	}

	hasStatusEnum := anyStatusField(service.Fields)
	hasBool := anyBoolField(service.Fields)
	hasActionColumn := hasDrawer || hasDelete
	// gridApi 被 drawer 关闭重载与删除后刷新消费;两者皆无时解构它就是 TS6133
	needsGridApi := hasDrawer || hasDelete
	gridApiDestructure := ""
	if needsGridApi {
		gridApiDestructure = ", gridApi"
	}

	// 搜索表单 schema
	var formSchemaItems []string
	searchFields := vbenSearchFormFields(service.Fields)
	for i := range searchFields {
		f := &searchFields[i]
		statusEnum := isStatusField(f)
		component := "Input"
		extraProps := "        placeholder: $t('ui.placeholder.input'),\n        allowClear: true,"
		if statusEnum {
			component = "Select"
			extraProps = "        placeholder: $t('ui.placeholder.select'),\n" +
				"        allowClear: true,\n" +
				"        options: statusList,\n" +
				"        showSearch: true,\n" +
				"        filterOption: (input: string, option: any) =>\n" +
				"          option.label.toLowerCase().includes(input.toLowerCase()),"
		}
		formSchemaItems = append(formSchemaItems, "    {\n"+
			"      component: '"+component+"',\n"+
			"      fieldName: '"+f.Name+"',\n"+
			"      label: $t('page."+modelCamel+"."+f.Name+"'),\n"+
			"      componentProps: {\n"+
			extraProps+"\n"+
			"      },\n"+
			"    },")
	}

	// 表格列
	var columnItems []string
	columnItems = append(columnItems, "    { title: $t('ui.table.seq'), type: 'seq', width: 50 },")

	tableFields := vbenTableFields(service.Fields)
	for i := range tableFields {
		field := &tableFields[i]
		lower := strings.ToLower(field.Name)

		switch {
		case field.IsBoolean:
			columnItems = append(columnItems, "    {\n"+
				"      title: $t('page."+modelCamel+"."+field.Name+"'),\n"+
				"      field: '"+field.Name+"',\n"+
				"      slots: { default: '"+field.Name+"' },\n"+
				"      minWidth: 50,\n"+
				"    },")
		case field.IsDate:
			columnItems = append(columnItems, "    {\n"+
				"      title: $t('ui.table."+field.Name+"'),\n"+
				"      field: '"+field.Name+"',\n"+
				"      formatter: 'formatDateTime',\n"+
				"      minWidth: 140,\n"+
				"    },")
		case field.IsEnum && strings.Contains(lower, "status"):
			columnItems = append(columnItems, "    {\n"+
				"      title: $t('ui.table.status'),\n"+
				"      field: '"+field.Name+"',\n"+
				"      slots: { default: 'status' },\n"+
				"      width: 95,\n"+
				"    },")
		case strings.Contains(lower, "description") || strings.Contains(lower, "remark"):
			columnItems = append(columnItems, "    {\n"+
				"      title: $t('ui.table.description'),\n"+
				"      field: '"+field.Name+"',\n"+
				"      minWidth: 120,\n"+
				"    },")
		case field.IsInteger && strings.Contains(lower, "sort"):
			columnItems = append(columnItems, "    {\n"+
				"      title: $t('ui.table.sortOrder'),\n"+
				"      field: '"+field.Name+"',\n"+
				"      minWidth: 100,\n"+
				"    },")
		default:
			columnItems = append(columnItems, "    {\n"+
				"      title: $t('page."+modelCamel+"."+field.Name+"'),\n"+
				"      field: '"+field.Name+"',\n"+
				"      minWidth: 120,\n"+
				"    },")
		}
	}

	if hasActionColumn {
		columnItems = append(columnItems, "    {\n"+
			"      title: $t('ui.table.action'),\n"+
			"      field: 'action',\n"+
			"      fixed: 'right',\n"+
			"      slots: { default: 'action' },\n"+
			"      width: 140,\n"+
			"    },")
	}

	// 布尔字段 slot 模板
	var boolSlotTemplates []string
	for i := range service.Fields {
		f := &service.Fields[i]
		if f.IsBoolean {
			boolSlotTemplates = append(boolSlotTemplates,
				"      <template #"+f.Name+"=\"{ row }\">\n"+
					"        <a-tag :color=\"enableBoolToColor(row."+f.Name+")\">\n"+
					"          {{ enableBoolToName(row."+f.Name+") }}\n"+
					"        </a-tag>\n"+
					"      </template>")
		}
	}

	statusSlotTemplate := ""
	if hasStatusEnum {
		statusSlotTemplate = "      <template #status=\"{ row }\">\n" +
			"        <a-tag :color=\"statusToColor(row.status)\">\n" +
			"          {{ statusToName(row.status) }}\n" +
			"        </a-tag>\n" +
			"      </template>"
	}

	// 导入列表:全部指向本服务 composable 文件(#/api 是宿主的聚合 barrel,
	// 生成的 composable 并未登记进去,引 barrel 会解析失败);模型类型与
	// PaginationQuery 不走 composable(它不 re-export),直取各自源模块。
	apiImports := []string{"fetchList" + modelPascal + "s"}
	if hasDelete {
		apiImports = append(apiImports, "useDelete"+modelPascal)
	}
	if hasStatusEnum {
		apiImports = append(apiImports, "statusList", "statusToColor", "statusToName")
	}
	if hasBool {
		apiImports = append(apiImports, "enableBoolToColor", "enableBoolToName")
	}

	// menu 键 = 路由模块域键 + 模型键(与 vben_router 的 title 同构;
	// modulePath 可能是 "permission/role" 形态,取首段作域键)
	domainKey := modulePath
	if i := strings.Index(modulePath, "/"); i >= 0 {
		domainKey = modulePath[:i]
	}
	menuTitleKey := "menu." + domainKey + "." + modelCamel

	// 组件导入按能力裁剪:TableActions 需有动作列、TableAddButton 需有创建;
	// notification/Lucide 图标只被对应动作引用,无动作时不导入(免 TS6133);
	// useVbenDrawer 只在有编辑抽屉时引入。
	var componentImports string
	if hasDrawer {
		componentImports += "import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';\n\n"
	} else {
		componentImports += "import { Page, type VbenFormProps } from '@vben/common-ui';\n\n"
	}
	if hasActionColumn {
		componentImports += "import { h } from 'vue';\n\n"
	}
	if hasDelete {
		componentImports += "import { notification } from 'ant-design-vue';\n\n"
	}
	if hasActionColumn {
		iconImports := "import {"
		if hasDrawer {
			iconImports += " LucideFilePenLine,"
		}
		if hasDelete {
			iconImports += " LucideTrash2,"
		}
		iconImports += " } from '@vben/icons';\n\n"
		componentImports += iconImports +
			"import TableActions from '#/components/TableActions.vue';\n" +
			"import type { TableAction } from '#/components/TableActions.vue';\n"
	}
	if hasDrawer {
		componentImports += "import TableAddButton from '#/components/TableAddButton.vue';\n"
	}
	componentImports += "import TableExportButton from '#/components/TableExportButton.vue';\n"

	drawerWiring := ""
	if hasDrawer {
		drawerWiring = `
const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: ` + modelPascal + `Drawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      gridApi.reload();
    }
  },
});

function openDrawer(create: boolean, row?: any) {
  drawerApi.setData({
    create,
    row,
  });
  drawerApi.open();
}

/* 创建 */
function handleCreate() {
  openDrawer(true);
}

/* 编辑 */
function handleEdit(row: any) {
  openDrawer(false, row);
}
`
	}

	var sb strings.Builder
	sb.WriteString(`<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

` + componentImports + `
import { useVbenVxeGrid } from '#/adapter/vxe-table';
`)

	_ = serviceName // 类型直取生成的客户端模块(composable 不 re-export 模型/分页类型)
	sb.WriteString("import type { " + prefix + "_" + modelPascal + " as " + modelPascal + " } from '#/api/generated/" + serviceName + "/service/v1';\n")
	sb.WriteString("import {\n  " + strings.Join(apiImports, ",\n  ") + ",\n} from '#/api/composables/" + fileName + "';\n")
	sb.WriteString("import { PaginationQuery } from '@go-wind/admin-core';\n")
	sb.WriteString("import { $t } from '#/locales';\n\n")
	if hasDrawer {
		sb.WriteString("import " + modelPascal + "Drawer from './" + fileName + "-drawer.vue';\n")
	}

	if hasDelete {
		sb.WriteString("\nconst { mutateAsync: delete" + modelPascal + " } = useDelete" + modelPascal + "();\n")
	}

	sb.WriteString(`
const formOptions: VbenFormProps = {
  collapsed: false,
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
` + strings.Join(formSchemaItems, "\n") + `
  ],
};

const gridOptions: VxeGridProps<` + modelPascal + `> = {
  height: 'auto',
  stripe: false,
  toolbarConfig: {
    custom: true,
    export: true,
    import: false,
    refresh: true,
    zoom: true,
  },
  exportConfig: {},
  pagerConfig: {},
  rowConfig: {
    isHover: true,
  },

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await fetchList` + modelPascal + `s(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues,
          }),
        );
      },
    },
  },

  columns: [
` + strings.Join(columnItems, "\n") + `
  ],
};

const [Grid` + gridApiDestructure + `] = useVbenVxeGrid({ gridOptions, formOptions });
` + drawerWiring)

	if hasDelete {
		sb.WriteString(`
/* 删除 */
async function handleDelete(row: any) {
  try {
    await delete` + modelPascal + `({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch {
    notification.error({
      message: $t('ui.notification.delete_failed'),
    });
  }
}
`)
	}

	// 操作列描述符(设计语言 §4 定式):行内 link 弱化钮「图标+文本」,
	// >3 个自动收「更多」;删除带 Popconfirm 确认,由 TableActions 统一执行。
	// 编辑/删除条目按服务能力条件生成,两者皆无时整个描述符函数省略。
	var editActionItem string
	if hasDrawer {
		editActionItem = `
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: handleEdit,
    },`
	}
	var deleteActionItem string
	if hasDelete {
		deleteActionItem = `
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.` + modelCamel + `.moduleName'),
        }),
      },
      onClick: handleDelete,
    },`
	}

	rowActionsBlock := ""
	if hasActionColumn {
		rowActionsBlock = `
/* 操作列描述符:编辑行内、删除 Popconfirm 确认(≤3 个全行内,定式由 TableActions 统一执行) */
function buildRowActions(): TableAction[] {
  return [` + editActionItem + deleteActionItem + `
  ];
}`
	}

	sb.WriteString(rowActionsBlock + `

/* 导出取数:导出按钮按页拉全量当前查询结果 */
const exportFetcher = (page: number, pageSize: number) =>
  fetchList` + modelPascal + `s(new PaginationQuery({ paging: { page, pageSize } }));
`)

	sb.WriteString("</script>\n\n<template>\n  <Page auto-content-height>\n")
	sb.WriteString("    <Grid :table-title=\"$t('" + menuTitleKey + "')\">\n")
	toolbarAdd := ""
	if hasDrawer {
		toolbarAdd = "\n        <TableAddButton @click=\"handleCreate\" />"
	}
	sb.WriteString(`      <template #toolbar-tools>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="` + modelCamel + `s" />` + toolbarAdd + `
      </template>
`)
	if len(boolSlotTemplates) > 0 {
		sb.WriteString(strings.Join(boolSlotTemplates, "\n") + "\n")
	}
	if statusSlotTemplate != "" {
		sb.WriteString(statusSlotTemplate + "\n")
	}
	if hasActionColumn {
		sb.WriteString(`      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
`)
	}
	drawerTag := ""
	if hasDrawer {
		drawerTag = "    <Drawer />\n"
	}
	sb.WriteString(`    </Grid>
` + drawerTag + `  </Page>
</template>
`)

	return sb.String()
}

// ==============================
// 编辑抽屉 xxx-drawer.vue
// ==============================

// vbenDrawerCode 生成 useVbenDrawer/useVbenForm 编辑抽屉
func vbenDrawerCode(service *ParsedService, serviceName string) string {
	modelPascal := toPascalCase(service.ModelName)
	modelCamel := toCamelCase(service.ModelName)

	crudPaths := GetCrudPaths(service)
	hasCreate := crudPaths.Create != nil
	hasUpdate := crudPaths.Update != nil

	formFields := vbenFormFields(service.Fields)

	// form schema
	var schemaItems []string
	usesEnumLists := map[string]bool{}
	for i := range formFields {
		f := &formFields[i]
		component, extraProps, defaultValue := vbenFormComponent(f, usesEnumLists)
		rules := vbenFormRules(f)

		item := "    {\n" +
			"      component: '" + component + "',\n" +
			"      fieldName: '" + f.Name + "',\n" +
			"      label: $t('page." + modelCamel + "." + f.Name + "'),"
		if defaultValue != nil {
			item += "\n      defaultValue: " + *defaultValue + ","
		}
		if rules != "" {
			item += "\n      rules: " + rules + ","
		}
		item += "\n      componentProps: {\n" + extraProps + "\n      },\n    },"
		schemaItems = append(schemaItems, item)
	}

	var apiImports []string
	if hasCreate {
		apiImports = append(apiImports, "useCreate"+modelPascal)
	}
	if hasUpdate {
		apiImports = append(apiImports, "useUpdate"+modelPascal)
	}
	for listVar := range usesEnumLists {
		apiImports = append(apiImports, listVar)
	}
	sort.Strings(apiImports)
	// 只读服务(仅 List/Get)没有 Create/Update,此时不能留下 `import {\n  ,\n}` 的空壳:
	// 那是一行都过不了解析的语法错误。引用路径指向本服务 composable 文件
	// (#/api 是宿主聚合 barrel,生成的 composable 并未登记进去)。
	apiImportBlock := ""
	if len(apiImports) > 0 {
		apiImportBlock = "import {\n  " + strings.Join(apiImports, ",\n  ") + ",\n} from '#/api/composables/" + service.KebabName + "';\n"
	}

	_ = serviceName
	var sb strings.Builder
	sb.WriteString(`<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { notification } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
` + apiImportBlock)

	if hasCreate {
		sb.WriteString("const { mutateAsync: create" + modelPascal + " } = useCreate" + modelPascal + "();\n")
	}
	if hasUpdate {
		sb.WriteString("const { mutateAsync: update" + modelPascal + " } = useUpdate" + modelPascal + "();\n")
	}

	sb.WriteString(`
const data = ref();

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.` + modelCamel + `.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.` + modelCamel + `.moduleName') }),
);

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  commonConfig: {
    componentProps: {
      class: 'w-full',
    },
  },
  schema: [
` + strings.Join(schemaItems, "\n") + `
  ],
});

// 关闭守卫:遮罩/ESC/X/取消统一,脏数据先确认(docs/form_drawer_close_guard.md)
const closeGuard = useFormCloseGuard(baseFormApi);

const [Drawer, drawerApi] = useVbenDrawer({
  onBeforeClose: () => closeGuard.onBeforeClose(),

  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {
    const validate = await baseFormApi.validate();
    if (!validate.valid) {
      return;
    }

    setLoading(true);

    const values = await baseFormApi.getValues();

    try {
      await (data.value?.create
        ? create` + modelPascal + `(values)
        : update` + modelPascal + `({ id: data.value.row.id, values }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      closeGuard.markClean();
    } catch {
      notification.error({
        message: data.value?.create
          ? $t('ui.notification.create_failed')
          : $t('ui.notification.update_failed'),
      });
    } finally {
      drawerApi.close();
      setLoading(false);
    }
  },

  async onOpenChange(isOpen: boolean) {
    if (isOpen) {
      data.value = drawerApi.getData<Record<string, any>>();

      // 无条件回填(row 为空时以空表单起底),创建模式不残留上次编辑值
      await baseFormApi.setValues(data.value?.row ?? {});
      await closeGuard.syncBaseline();
      setLoading(false);
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ loading });
}
</script>

<template>
  <Drawer :title="getTitle">
    <BaseForm />
  </Drawer>
</template>
`)

	return sb.String()
}

// vbenFormComponent 推断 useVbenForm schema 的组件类型。枚举选项统一引用
// composable 导出的 <name>List(statusList/enableBoolList 同机制),引用登记进
// usesEnumLists 由调用方生成 import——模板/选项引用与声明必须同源。
func vbenFormComponent(field *ParsedField, usesEnumLists map[string]bool) (component, extraProps string, defaultValue *string) {
	inputProps := func() string {
		return "        placeholder: $t('ui.placeholder.input'),\n        allowClear: true,"
	}

	if field.IsBoolean {
		usesEnumLists["enableBoolList"] = true
		dv := "false"
		if field.Name == "isEnabled" || field.Name == "isDefault" {
			dv = "true"
		}
		return "RadioGroup",
			"        optionType: 'button',\n" +
				"        buttonStyle: 'solid',\n" +
				"        class: 'flex flex-wrap',\n" +
				"        options: enableBoolList,",
			&dv
	}
	if field.IsEnum && len(field.EnumValues) > 0 {
		listVar := field.Name + "List"
		usesEnumLists[listVar] = true
		dv := "'" + firstEnumOn(*field) + "'"
		if len(field.EnumValues) <= 3 {
			return "RadioGroup",
				"        optionType: 'button',\n" +
					"        buttonStyle: 'solid',\n" +
					"        class: 'flex flex-wrap',\n" +
					"        options: " + listVar + ",",
				&dv
		}
		return "Select",
			"        placeholder: $t('ui.placeholder.select'),\n" +
				"        allowClear: true,\n" +
				"        options: " + listVar + ",\n" +
				"        showSearch: true,\n" +
				"        filterOption: (input: string, option: any) =>\n" +
				"          option.label.toLowerCase().includes(input.toLowerCase()),",
			&dv
	}
	if field.IsInteger && strings.Contains(strings.ToLower(field.Name), "sort") {
		dv := "1"
		return "InputNumber", inputProps(), &dv
	}
	lower := strings.ToLower(field.Name)
	if strings.Contains(lower, "description") || strings.Contains(lower, "remark") {
		return "Textarea", inputProps(), nil
	}
	return "Input", inputProps(), nil
}

// vbenFormRules 推断表单校验规则（空串 = 无规则）
func vbenFormRules(field *ParsedField) string {
	if field.IsBoolean {
		return ""
	}
	switch field.Name {
	case "sortOrder", "description", "remark":
		return ""
	}
	if field.IsEnum && len(field.EnumValues) > 0 {
		return "'selectRequired'"
	}
	return "'required'"
}
