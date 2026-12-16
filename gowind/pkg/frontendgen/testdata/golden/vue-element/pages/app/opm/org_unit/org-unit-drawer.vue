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
      <ElFormItem :label="$t('pages.orgUnit.leader')" prop="leader">
        <ElInput
          v-model="drawer.formData.leader"
          :placeholder="$t('common.placeholder.input')"
          clearable
        />
      </ElFormItem>

      <ElFormItem :label="$t('pages.orgUnit.name')" prop="name">
        <ElInput
          v-model="drawer.formData.name"
          :placeholder="$t('common.placeholder.input')"
          clearable
        />
      </ElFormItem>

      <ElFormItem :label="$t('pages.orgUnit.parentId')" prop="parentId">
        <ElInput
          v-model="drawer.formData.parentId"
          :placeholder="$t('common.placeholder.input')"
          clearable
        />
      </ElFormItem>

      <ElFormItem :label="$t('pages.orgUnit.sortOrder')" prop="sortOrder">
        <ElInputNumber
          v-model="drawer.formData.sortOrder"
          :min="1"
          style="width: 100%"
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
  useCreateOrgUnit,
  useUpdateOrgUnit,
} from "@/api/composables/org-unit";
import { $t } from "@go-wind/admin-element";

const emit = defineEmits<{
  success: [];
}>();
const { mutateAsync: createOrgUnit } = useCreateOrgUnit();
const { mutateAsync: updateOrgUnit } = useUpdateOrgUnit();

const formRef = ref();

const drawer = useDrawerForm({
  moduleKey: "pages.orgUnit.moduleName",
  defaults: {
    leader: "",
    name: "",
    parentId: 1,
    sortOrder: 1,
  },
  createFn: createOrgUnit,
  updateFn: (id, values) => updateOrgUnit({ id, values }),
});

// 表单验证规则
const formRules = {
  leader: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  name: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  parentId: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
};

// 包装 open:编辑模式下显式回填表单声明字段(避免 useDrawerForm 默认不回填
// 导致编辑态空白;也避免把 id/createdAt 等不可变字段拷进 formData)
function open(data?: { create?: boolean; row?: any }) {
  drawer.open(data, (row: any) => {
    if (!row) return;
    drawer.formData.leader = row.leader ?? "";
    drawer.formData.name = row.name ?? "";
    drawer.formData.parentId = row.parentId ?? 1;
    drawer.formData.sortOrder = row.sortOrder ?? 1;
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
