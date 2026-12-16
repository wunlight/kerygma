<script setup lang="ts">
interface Props {
  data: PermissionDTO
}
const props = defineProps<Props>()

interface Emit {
  'success': []
}
const emit = defineEmits<Emit>()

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

const handleDelete = async () => {
  try {
    await $fetch(`/api/permissions/${props.data.id}`, {
      method: "DELETE",
    });
    closeDialog();
    emit('success')
  } catch (e) {
    console.error("Failed to delete permission", e);
  }
};
</script>

<template>
  <slot name="trigger" :open-dialog="openDialog" />

  <UiDialog v-model="showDialog">
    <div class="card-surface flex flex-col gap-3 p-3 rounded-md">
      <div class="flex items-center justify-between gap-3">
        <h6 class="font-medium text-xl">Delete Permission</h6>
        <button class="btn plain text no-padding" @click="closeDialog">
          <span class="icon-[tabler--x]"></span>
        </button>
      </div>
      <hr />
      <p class="max-w-sm">
        Are you sure you want to delete <span class="text-red-500">{{ data.key }}</span>? This action cannot be undone.
      </p>
      <hr />
      <div class="flex justify-end gap-3">
        <button class="btn plain outlined" @click="closeDialog">
          <span>Cancel</span>
        </button>
        <button class="btn danger outlined" @click="handleDelete">
          <span>Delete</span>
        </button>
      </div>
    </div>
  </UiDialog>
</template>
