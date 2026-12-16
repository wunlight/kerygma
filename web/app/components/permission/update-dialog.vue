<script setup lang="ts">
interface Props {
  data: PermissionDTO;
}
const props = defineProps<Props>();

interface Emit {
  success: [];
}
const emit = defineEmits<Emit>();

const createForm = (): PermissionForm => ({
  key: props.data.key ?? "",
  description: props.data.description ?? "",
});

const form = ref<PermissionForm>(createForm());
const showDialog = ref<boolean>(false);

const resetForm = () => {
  form.value = createForm();
};

const openDialog = () => {
  showDialog.value = true;
};

const closeDialog = () => {
  showDialog.value = false;
  resetForm();
};

const handleSubmit = async () => {
  try {
    await $fetch(`/api/permissions/${props.data.id}`, {
      method: "PUT",
      body: form.value,
    });
    closeDialog();
    emit("success");
  } catch (e) {
    console.error("Failed to update permission", e);
  }
};
</script>

<template>
  <slot name="trigger" :open-dialog="openDialog" />

  <UiDialog v-model="showDialog">
    <form @submit.prevent="handleSubmit" class="card-surface flex flex-col gap-3 p-3 rounded-md">
      <div class="flex items-center justify-between gap-3">
        <h6 class="font-medium text-xl">Edit Permission</h6>
        <button class="btn plain text no-padding" @click="closeDialog">
          <span class="icon-[tabler--x]"></span>
        </button>
      </div>
      <hr />
      <PermissionForm v-model="form" />
      <hr />
      <div class="flex justify-end gap-3">
        <button type="button" class="btn plain outlined" @click="closeDialog">
          <span>Cancel</span>
        </button>
        <button type="submit" class="btn">
          <span>Save Changes</span>
        </button>
      </div>
    </form>
  </UiDialog>
</template>
