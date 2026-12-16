<template>
  <ProModal
    v-model:visible="drawer.visible.value"
    :close-guard="drawer.guard"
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
      <ElFormItem :label="$t('pages.apiAuditLog.duration')" prop="duration">
        <ElInput
          v-model="drawer.formData.duration"
          :placeholder="$t('common.placeholder.input')"
          clearable
        />
      </ElFormItem>

      <ElFormItem :label="$t('pages.apiAuditLog.ipAddress')" prop="ipAddress">
        <ElInput
          v-model="drawer.formData.ipAddress"
          :placeholder="$t('common.placeholder.input')"
          clearable
        />
      </ElFormItem>

      <ElFormItem :label="$t('pages.apiAuditLog.isSuccess')" prop="isSuccess">
        <ElRadioGroup v-model="drawer.formData.isSuccess">
          <ElRadioButton
            v-for="item in enableBoolList"
            :key="String(item.value)"
            :value="item.value"
          >
            {{ item.label }}
          </ElRadioButton>
        </ElRadioGroup>
      </ElFormItem>

      <ElFormItem :label="$t('pages.apiAuditLog.operatorName')" prop="operatorName">
        <ElInput
          v-model="drawer.formData.operatorName"
          :placeholder="$t('common.placeholder.input')"
          clearable
        />
      </ElFormItem>

      <ElFormItem :label="$t('pages.apiAuditLog.requestMethod')" prop="requestMethod">
        <ElSelect
          v-model="drawer.formData.requestMethod"
          :placeholder="$t('common.placeholder.select')"
          style="width: 100%"
        >
          <ElOption
            v-for="item in requestMethodList"
            :key="String(item.value)"
            :label="item.label"
            :value="item.value"
          />
        </ElSelect>
      </ElFormItem>

      <ElFormItem :label="$t('pages.apiAuditLog.requestPath')" prop="requestPath">
        <ElInput
          v-model="drawer.formData.requestPath"
          :placeholder="$t('common.placeholder.input')"
          clearable
        />
      </ElFormItem>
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
import {
  enableBoolList,
  requestMethodList,
} from "@/api/composables/api-audit-log";
import { $t } from "@go-wind/admin-element";

const emit = defineEmits<{
  success: [];
}>();



const formRef = ref();

const drawer = useDrawerForm({
  moduleKey: "pages.apiAuditLog.moduleName",
  defaults: {
    duration: 1,
    ipAddress: "",
    isSuccess: false,
    operatorName: "",
    requestMethod: "GET",
    requestPath: "",
  },
  createFn: createApiAuditLog,
  updateFn: (id, values) => updateApiAuditLog({ id, values }),
});

// 表单验证规则
const formRules = {
  duration: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  ipAddress: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  operatorName: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  requestMethod: [{ required: true, message: $t("common.validation.required"), trigger: "change" }],
  requestPath: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
};

// 包装 open:编辑模式下显式回填表单声明字段(避免 useDrawerForm 默认不回填
// 导致编辑态空白;也避免把 id/createdAt 等不可变字段拷进 formData)
function open(data?: { create?: boolean; row?: any }) {
  drawer.open(data, (row: any) => {
    if (!row) return;
    drawer.formData.duration = row.duration ?? 1;
    drawer.formData.ipAddress = row.ipAddress ?? "";
    drawer.formData.isSuccess = row.isSuccess ?? false;
    drawer.formData.operatorName = row.operatorName ?? "";
    drawer.formData.requestMethod = row.requestMethod ?? "GET";
    drawer.formData.requestPath = row.requestPath ?? "";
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
