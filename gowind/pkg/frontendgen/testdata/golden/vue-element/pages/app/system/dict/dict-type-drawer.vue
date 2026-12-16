<template>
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
      <ElFormItem :label="$t('pages.dictType.code')" prop="code">
        <ElInput
          v-model="drawer.formData.code"
          :placeholder="$t('common.placeholder.input')"
          clearable
        />
      </ElFormItem>

      <ElFormItem :label="$t('pages.dictType.isEnabled')" prop="isEnabled">
        <ElRadioGroup v-model="drawer.formData.isEnabled">
          <ElRadioButton
            v-for="item in enableBoolList"
            :key="String(item.value)"
            :value="item.value"
          >
            {{ item.label }}
          </ElRadioButton>
        </ElRadioGroup>
      </ElFormItem>

      <ElFormItem :label="$t('pages.dictType.name')" prop="name">
        <ElInput
          v-model="drawer.formData.name"
          :placeholder="$t('common.placeholder.input')"
          clearable
        />
      </ElFormItem>

      <ElFormItem :label="$t('pages.dictType.remark')" prop="remark">
        <ElInput
          v-model="drawer.formData.remark"
          type="textarea"
          :rows="3"
          :placeholder="$t('common.placeholder.input')"
          
        />
      </ElFormItem>

      <ElFormItem :label="$t('pages.dictType.sortOrder')" prop="sortOrder">
        <ElInputNumber
          v-model="drawer.formData.sortOrder"
          :min="1"
          style="width: 100%"
        />
      </ElFormItem>

      <ElFormItem :label="$t('pages.dictType.status')" prop="status">
        <ElRadioGroup v-model="drawer.formData.status">
          <ElRadioButton
            v-for="item in statusList"
            :key="String(item.value)"
            :value="item.value"
          >
            {{ item.label }}
          </ElRadioButton>
        </ElRadioGroup>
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
  statusList,
  useCreateDictType,
  useUpdateDictType,
} from "@/api/composables/dict-type";
import { $t } from "@go-wind/admin-element";

const emit = defineEmits<{
  success: [];
}>();
const { mutateAsync: createDictType } = useCreateDictType();
const { mutateAsync: updateDictType } = useUpdateDictType();

const formRef = ref();

const drawer = useDrawerForm({
  moduleKey: "pages.dictType.moduleName",
  defaults: {
    code: "",
    isEnabled: true,
    name: "",
    remark: "",
    sortOrder: 1,
    status: "ON",
  },
  createFn: createDictType,
  updateFn: (id, values) => updateDictType({ id, values }),
});

// 表单验证规则
const formRules = {
  code: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  name: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  status: [{ required: true, message: $t("common.validation.required"), trigger: "change" }],
};

// 包装 open:编辑模式下显式回填表单声明字段(避免 useDrawerForm 默认不回填
// 导致编辑态空白;也避免把 id/createdAt 等不可变字段拷进 formData)
function open(data?: { create?: boolean; row?: any }) {
  drawer.open(data, (row: any) => {
    if (!row) return;
    drawer.formData.code = row.code ?? "";
    drawer.formData.isEnabled = row.isEnabled ?? true;
    drawer.formData.name = row.name ?? "";
    drawer.formData.remark = row.remark ?? "";
    drawer.formData.sortOrder = row.sortOrder ?? 1;
    drawer.formData.status = row.status ?? "ON";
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
