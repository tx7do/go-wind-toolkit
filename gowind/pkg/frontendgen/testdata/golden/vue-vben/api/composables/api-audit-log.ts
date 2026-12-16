import { computed } from 'vue';
import { $t } from '@vben/locales';
import type {
  auditservicev1_GetApiAuditLogRequest,
  auditservicev1_ListApiAuditLogResponse,
  auditservicev1_ApiAuditLog,
} from '#/api/generated/admin/service/v1';

import {
  useMutation,
  type UseMutationOptions,
  useQuery,
  type UseQueryOptions,
} from '@tanstack/vue-query';

import { apiClient } from '#/api/client';
import { queryClient } from '#/plugins/vue-query';
import { makeUpdateMask, type PaginationQuery } from '@go-wind/admin-core';

// ==============================
// ApiAuditLog 管理
// ==============================

export function useListApiAuditLogs(
  query: PaginationQuery,
  options?: UseQueryOptions<auditservicev1_ListApiAuditLogResponse, Error>,
) {
  return useQuery({
    queryKey: ['listApiAuditLogs', query],
    queryFn: () => apiClient.apiAuditLogService.List(query.toRawParams()),
    ...options,
  });
}

export async function fetchListApiAuditLogs(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ['listApiAuditLogs', params],
    queryFn: () => apiClient.apiAuditLogService.List(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

export function useGetApiAuditLog(
  req: auditservicev1_GetApiAuditLogRequest,
  options?: UseQueryOptions<auditservicev1_ApiAuditLog, Error>,
) {
  return useQuery({
    queryKey: ['getApiAuditLog', req],
    queryFn: () => apiClient.apiAuditLogService.Get(req),
    ...options,
  });
}


// ==============================
// 枚举/布尔展示助手
// ==============================

// 请求方法 选项与展示助手(admin shared.ts 同款)
export const requestMethodList = computed(() => [
  { value: 'GET', label: $t('enum.requestMethod.GET') },
  { value: 'POST', label: $t('enum.requestMethod.POST') },
  { value: 'PUT', label: $t('enum.requestMethod.PUT') },
  { value: 'DELETE', label: $t('enum.requestMethod.DELETE') },
]);

export function requestMethodToName(requestMethod: 'GET' | 'POST' | 'PUT' | 'DELETE' | undefined) {
  const matchedItem = requestMethodList.value.find((item) => item.value === requestMethod);
  return matchedItem ? matchedItem.label : "";
}

export function requestMethodToColor(requestMethod: 'GET' | 'POST' | 'PUT' | 'DELETE' | undefined): 'default' | 'success' {
  return requestMethod === 'GET' ? 'success' : 'default';
}

// 启用/禁用布尔展示助手(admin shared.ts 同款)
export const enableBoolList = computed(() => [
  { value: true, label: $t('enum.enable.true') },
  { value: false, label: $t('enum.enable.false') },
]);

export function enableBoolToName(enable: boolean | undefined) {
  const matchedItem = enableBoolList.value.find((item) => item.value === enable);
  return matchedItem ? matchedItem.label : "";
}

export function enableBoolToColor(enable: boolean | undefined): 'default' | 'success' {
  return enable ? 'success' : 'default';
}
