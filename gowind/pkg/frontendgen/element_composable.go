package frontendgen

import "strings"

// elementComposableCode 生成 api/composables/*.ts（对应 TS 版 composable-template.ts）
// 直接使用 @/api/client 的 apiClient 单例调用 Service Client。
func elementComposableCode(service *ParsedService, serviceName string) string {
	crudPaths := GetCrudPaths(service)
	hasList := crudPaths.List != nil
	hasGet := crudPaths.Get != nil
	hasCreate := crudPaths.Create != nil
	hasUpdate := crudPaths.Update != nil
	hasDelete := crudPaths.Delete != nil

	modelPascal := toPascalCase(service.ModelName)
	prefix := service.TypePrefix
	client := "apiClient." + service.ClientGetterName

	var sb strings.Builder

	// 枚举/布尔展示助手:页面 slot 与抽屉选项引用的 statusToName/enableBoolList
	// 等符号由本文件导出,import 与声明同源。
	helperPlan := planEnumHelpers(service.Fields)
	if helperImports := enumHelperImports(helperPlan, FrameworkVueElement); helperImports != "" {
		sb.WriteString(helperImports)
	}

	// tanstack 导入按变更能力裁剪(vben 宿主 noUnusedLocals,未用导入直接
	// TS6133;ele 同口径保持一致)
	mutationDeps := hasCreate || hasUpdate || hasDelete
	if mutationDeps {
		sb.WriteString(`import {
  useMutation,
  type UseMutationOptions,
  useQuery,
  type UseQueryOptions,
} from "@tanstack/vue-query";
`)
	} else {
		sb.WriteString(`import {
  useQuery,
  type UseQueryOptions,
} from "@tanstack/vue-query";
`)
	}

	var typeImports []string
	if hasList {
		typeImports = append(typeImports, prefix+"_List"+modelPascal+"Response")
	}
	if hasGet {
		// useGet 的 req 参数类型,漏 import 会产生 TS2304(被 golden 逐字节
		// 比对漏掉,由 scratch 宿主 vue-tsc 验证抓出)
		typeImports = append(typeImports, prefix+"_Get"+modelPascal+"Request")
		typeImports = append(typeImports, prefix+"_"+modelPascal)
	}
	if hasDelete {
		typeImports = append(typeImports, prefix+"_Delete"+modelPascal+"Request")
	}
	if len(typeImports) > 0 {
		sb.WriteString("import type {\n")
		for _, t := range typeImports {
			sb.WriteString("  " + t + ",\n")
		}
		sb.WriteString("} from \"@/api/generated/" + serviceName + "/service/v1\";\n")
	}

	if hasUpdate {
		sb.WriteString(`import { makeUpdateMask, type PaginationQuery } from "@go-wind/admin-core";
`)
	} else {
		sb.WriteString(`import { type PaginationQuery } from "@go-wind/admin-core";
`)
	}
	sb.WriteString(`import { apiClient } from "@/api/client";
import { queryClient } from "@/plugins/vue-query";

`)

	if hasList {
		sb.WriteString(`export function useList` + modelPascal + `s(
  query: PaginationQuery,
  options?: UseQueryOptions<` + prefix + `_List` + modelPascal + `Response, Error>
) {
  return useQuery({
    queryKey: ["list` + modelPascal + `s", query],
    queryFn: () => ` + client + `.List(query.toRawParams()),
    ...options,
  });
}

export async function fetchList` + modelPascal + `s(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ["list` + modelPascal + `s", params],
    queryFn: () => ` + client + `.List(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}
`)
	}

	if hasGet {
		sb.WriteString(`
export function useGet` + modelPascal + `(
  req: ` + prefix + `_Get` + modelPascal + `Request,
  options?: UseQueryOptions<` + prefix + `_` + modelPascal + `, Error>
) {
  return useQuery({
    queryKey: ["get` + modelPascal + `", req],
    queryFn: () => ` + client + `.Get(req),
    ...options,
  });
}
`)
	}

	if hasCreate {
		sb.WriteString(`
export function useCreate` + modelPascal + `(options?: UseMutationOptions<{}, Error, Record<string, any>>) {
  return useMutation({
    mutationFn: (values) =>
      ` + client + `.Create({ data: { ...values } as ` + prefix + `_` + modelPascal + ` }),
    ...options,
  });
}
`)
	}

	if hasUpdate {
		sb.WriteString(`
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

export function useUpdate` + modelPascal + `(
  options?: UseMutationOptions<{}, Error, { id: string; values: Record<string, any> }>
) {
  return useMutation({
    mutationFn: ({ id, values }: { id: string; values: Record<string, any> }) =>
      ` + client + `.Update({
        id,
        data: { ...values } as any,
        updateMask: makeUpdateMask(flattenMaskKeys(values ?? {})),
      }),
    ...options,
  });
}
`)
	}

	if hasDelete {
		sb.WriteString(`
export function useDelete` + modelPascal + `(
  options?: UseMutationOptions<{}, Error, ` + prefix + `_Delete` + modelPascal + `Request>
) {
  return useMutation({
    mutationFn: (req) => ` + client + `.Delete(req),
    ...options,
  });
}
`)
	}

	sb.WriteString(enumHelperBlock(helperPlan, FrameworkVueElement))

	return sb.String()
}
