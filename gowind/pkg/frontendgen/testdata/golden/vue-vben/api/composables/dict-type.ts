import { computed } from 'vue';
import { $t } from '@vben/locales';
import type {
  dictservicev1_DeleteDictTypeRequest,
  dictservicev1_GetDictTypeRequest,
  dictservicev1_ListDictTypeResponse,
  dictservicev1_DictType,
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
// DictType 管理
// ==============================

export function useListDictTypes(
  query: PaginationQuery,
  options?: UseQueryOptions<dictservicev1_ListDictTypeResponse, Error>,
) {
  return useQuery({
    queryKey: ['listDictTypes', query],
    queryFn: () => apiClient.dictTypeService.List(query.toRawParams()),
    ...options,
  });
}

export async function fetchListDictTypes(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ['listDictTypes', params],
    queryFn: () => apiClient.dictTypeService.List(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

export function useGetDictType(
  req: dictservicev1_GetDictTypeRequest,
  options?: UseQueryOptions<dictservicev1_DictType, Error>,
) {
  return useQuery({
    queryKey: ['getDictType', req],
    queryFn: () => apiClient.dictTypeService.Get(req),
    ...options,
  });
}

export function useCreateDictType(
  options?: UseMutationOptions<object, Error, Record<string, any>>,
) {
  return useMutation({
    mutationFn: (values) =>
      apiClient.dictTypeService.Create({ data: { ...values } as dictservicev1_DictType }),
    ...options,
  });
}

// 嵌套对象按 'a.b' 点路径进更新掩码:后端 fieldmask 只认点路径,裸键
// (如裸 'meta')会让嵌套字段的子字段静默不更新。
function flattenMaskKeys(values: Record<string, any>): string[] {
  const keys: string[] = [];
  const walk = (prefix: string, obj: Record<string, any>) => {
    for (const [key, value] of Object.entries(obj ?? {})) {
      const path = prefix ? prefix + '.' + key : key;
      if (value !== null && typeof value === 'object' && !Array.isArray(value)) {
        walk(path, value as Record<string, any>);
      } else {
        keys.push(path);
      }
    }
  };
  walk('', values);
  return keys;
}

export function useUpdateDictType(
  options?: UseMutationOptions<
    object,
    Error,
    { id: string; values: Record<string, any> }
  >,
) {
  return useMutation({
    mutationFn: ({ id, values }: { id: string; values: Record<string, any> }) =>
      apiClient.dictTypeService.Update({
        id,
        data: { ...values } as any,
        updateMask: makeUpdateMask(flattenMaskKeys(values ?? {})),
      }),
    ...options,
  });
}

export function useDeleteDictType(
  options?: UseMutationOptions<
    object,
    Error,
    dictservicev1_DeleteDictTypeRequest
  >,
) {
  return useMutation({
    mutationFn: (req) => apiClient.dictTypeService.Delete(req),
    ...options,
  });
}

// ==============================
// 枚举/布尔展示助手
// ==============================

// 状态 选项与展示助手(admin shared.ts 同款)
export const statusList = computed(() => [
  { value: 'ON', label: $t('enum.status.ON') },
  { value: 'OFF', label: $t('enum.status.OFF') },
]);

export function statusToName(status: 'ON' | 'OFF' | undefined) {
  const matchedItem = statusList.value.find((item) => item.value === status);
  return matchedItem ? matchedItem.label : "";
}

export function statusToColor(status: 'ON' | 'OFF' | undefined): 'default' | 'success' {
  return status === 'ON' ? 'success' : 'default';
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
