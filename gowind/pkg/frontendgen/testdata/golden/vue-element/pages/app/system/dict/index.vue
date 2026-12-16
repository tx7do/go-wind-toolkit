<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <!-- 是否启用 -->
      <template #isEnabled="scope: any">
        <ElTag size="small" :type="enableBoolToType(scope.row.isEnabled)" effect="plain">
          {{ enableBoolToName(scope.row.isEnabled) }}
        </ElTag>
      </template>

      <!-- 状态 -->
      <template #status="scope: any">
        <ElTag size="small" :type="statusToType(scope.row.status)" effect="plain" round>
          {{ statusToName(scope.row.status) }}
        </ElTag>
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    
    <DictTypeDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { ElTag } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import DictTypeDrawer from "./dict-type-drawer.vue";

import {
  enableBoolToName,
  enableBoolToType,
  fetchListDictTypes,
  useDeleteDictType,
  statusToName,
  statusToType,
} from "@/api/composables/dict-type";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";
const { mutateAsync: deleteDictType } = useDeleteDictType();

const pageRef = ref();
const drawerRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.dictType.code"),
        field: "code",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.dictType.name"),
        field: "name",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.dictType.status"),
        field: "status",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListDictTypes(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteDictType({ id: ids as any });
    },
    toolbar: [],
    toolbarRight: ["add"],
    defaultToolbar: ["refresh", "filter"],
    tableAttrs: { border: true, stripe: false },
    columns: [
      { type: "index", label: $t("common.table.seq"), width: 60 },
      {
        prop: "code",
        label: $t("pages.dictType.code"),
        minWidth: 120,
        fixed: "left",
      },
      {
        prop: "isEnabled",
        label: $t("pages.dictType.isEnabled"),
        width: 100,
        slotName: "isEnabled",
      },
      {
        prop: "name",
        label: $t("pages.dictType.name"),
        minWidth: 120,
      },
      {
        prop: "remark",
        label: $t("pages.dictType.remark"),
        minWidth: 120,
      },
      {
        prop: "sortOrder",
        label: $t("common.table.sortOrder"),
        width: 100,
        align: "right",
      },
      {
        prop: "status",
        label: $t("pages.dictType.status"),
        width: 100,
        slotName: "status",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 150,
        cellType: "tool",
        buttons: [
          { name: "edit", label: $t("common.button.edit"), icon: "lucide:pen-line" },
          { name: "delete", label: $t("common.button.delete"), icon: "lucide:trash-2", attrs: { type: "danger" } },
        ],
      },
    ],
  },
}));

function handleAdd() {
  drawerRef.value?.open();
}

function handleEdit(row: any) {
  drawerRef.value?.open(row);
}

function handleSuccess() {
  pageRef.value?.refresh();
}
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  flex-shrink: 0;
}
</style>
