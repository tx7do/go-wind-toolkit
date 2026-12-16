<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { Page, type VbenFormProps } from '@vben/common-ui';

import TableExportButton from '#/components/TableExportButton.vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import type { auditservicev1_ApiAuditLog as ApiAuditLog } from '#/api/generated/admin/service/v1';
import {
  fetchListApiAuditLogs,
  enableBoolToColor,
  enableBoolToName,
} from '#/api/composables/api-audit-log';
import { PaginationQuery } from '@go-wind/admin-core';
import { $t } from '#/locales';


const formOptions: VbenFormProps = {
  collapsed: false,
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'duration',
      label: $t('page.apiAuditLog.duration'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'ipAddress',
      label: $t('page.apiAuditLog.ipAddress'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'operatorName',
      label: $t('page.apiAuditLog.operatorName'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'requestMethod',
      label: $t('page.apiAuditLog.requestMethod'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'requestPath',
      label: $t('page.apiAuditLog.requestPath'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<ApiAuditLog> = {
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
        return await fetchListApiAuditLogs(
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
      title: $t('page.apiAuditLog.duration'),
      field: 'duration',
      minWidth: 120,
    },
    {
      title: $t('page.apiAuditLog.ipAddress'),
      field: 'ipAddress',
      minWidth: 120,
    },
    {
      title: $t('page.apiAuditLog.isSuccess'),
      field: 'isSuccess',
      slots: { default: 'isSuccess' },
      minWidth: 50,
    },
    {
      title: $t('ui.table.operatedAt'),
      field: 'operatedAt',
      formatter: 'formatDateTime',
      minWidth: 140,
    },
    {
      title: $t('page.apiAuditLog.operatorName'),
      field: 'operatorName',
      minWidth: 120,
    },
    {
      title: $t('page.apiAuditLog.requestMethod'),
      field: 'requestMethod',
      minWidth: 120,
    },
    {
      title: $t('page.apiAuditLog.requestPath'),
      field: 'requestPath',
      minWidth: 120,
    },
  ],
};

const [Grid] = useVbenVxeGrid({ gridOptions, formOptions });


/* 导出取数:导出按钮按页拉全量当前查询结果 */
const exportFetcher = (page: number, pageSize: number) =>
  fetchListApiAuditLogs(new PaginationQuery({ paging: { page, pageSize } }));
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.log.apiAuditLog')">
      <template #toolbar-tools>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="apiAuditLogs" />
      </template>
      <template #isSuccess="{ row }">
        <a-tag :color="enableBoolToColor(row.isSuccess)">
          {{ enableBoolToName(row.isSuccess) }}
        </a-tag>
      </template>
    </Grid>
  </Page>
</template>
