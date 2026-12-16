<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';

import { h } from 'vue';

import { notification } from 'ant-design-vue';

import { LucideFilePenLine, LucideTrash2, } from '@vben/icons';

import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableAddButton from '#/components/TableAddButton.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import type { permissionservicev1_Role as Role } from '#/api/generated/admin/service/v1';
import {
  fetchListRoles,
  useDeleteRole,
  statusList,
  statusToColor,
  statusToName,
  enableBoolToColor,
  enableBoolToName,
} from '#/api/composables/role';
import { PaginationQuery } from '@go-wind/admin-core';
import { $t } from '#/locales';

import RoleDrawer from './role-drawer.vue';

const { mutateAsync: deleteRole } = useDeleteRole();

const formOptions: VbenFormProps = {
  collapsed: false,
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'code',
      label: $t('page.role.code'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.role.name'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('page.role.status'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
        options: statusList,
        showSearch: true,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
      },
    },
    {
      component: 'Input',
      fieldName: 'tenantName',
      label: $t('page.role.tenantName'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<Role> = {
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
        return await fetchListRoles(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues,
          }),
        );
      },
    },
  },

  columns: [
    { title: $t('ui.table.seq'), type: 'seq', width: 50 },
    {
      title: $t('page.role.code'),
      field: 'code',
      minWidth: 120,
    },
    {
      title: $t('ui.table.description'),
      field: 'description',
      minWidth: 120,
    },
    {
      title: $t('page.role.isProtected'),
      field: 'isProtected',
      slots: { default: 'isProtected' },
      minWidth: 50,
    },
    {
      title: $t('page.role.name'),
      field: 'name',
      minWidth: 120,
    },
    {
      title: $t('ui.table.sortOrder'),
      field: 'sortOrder',
      minWidth: 100,
    },
    {
      title: $t('ui.table.status'),
      field: 'status',
      slots: { default: 'status' },
      width: 95,
    },
    {
      title: $t('page.role.tenantName'),
      field: 'tenantName',
      minWidth: 120,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 140,
    },
  ],
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: RoleDrawer,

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

/* 删除 */
async function handleDelete(row: any) {
  try {
    await deleteRole({ id: row.id });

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

/* 操作列描述符:编辑行内、删除 Popconfirm 确认(≤3 个全行内,定式由 TableActions 统一执行) */
function buildRowActions(): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: handleEdit,
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.role.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}

/* 导出取数:导出按钮按页拉全量当前查询结果 */
const exportFetcher = (page: number, pageSize: number) =>
  fetchListRoles(new PaginationQuery({ paging: { page, pageSize } }));
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.permission.role')">
      <template #toolbar-tools>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="roles" />
        <TableAddButton @click="handleCreate" />
      </template>
      <template #isProtected="{ row }">
        <a-tag :color="enableBoolToColor(row.isProtected)">
          {{ enableBoolToName(row.isProtected) }}
        </a-tag>
      </template>
      <template #status="{ row }">
        <a-tag :color="statusToColor(row.status)">
          {{ statusToName(row.status) }}
        </a-tag>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />
  </Page>
</template>
