<script setup lang="ts">
interface Emit {
  success: [];
}
const emit = defineEmits<Emit>();

const { data: roleOptions } = useFetch<RoleDTO[]>("/api/roles", {
  key: "role-options",
  default: () => [],
});

const createForm = (): CreateUserForm => ({
  email: "",
  name: "",
  password: "",
  role_id: "",
});

const form = ref<CreateUserForm>(createForm());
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
    await $fetch("/api/users", {
      method: "POST",
      body: form.value,
    });
    closeDialog();
    emit("success");
  } catch (e) {
    console.error("failed to create user", e);
  }
};
</script>

<template>
  <slot name="trigger" :open-dialog="openDialog" />

  <UiDialog v-model="showDialog">
    <form @submit.prevent="handleSubmit" class="card-surface flex flex-col gap-3 p-3 rounded-md">
      <div class="flex items-center justify-between gap-3">
        <h6 class="font-medium text-xl">Add New User</h6>
        <button class="btn plain text no-padding" @click="closeDialog">
          <span class="icon-[tabler--x]"></span>
        </button>
      </div>
      <hr />
      <div class="flex flex-col gap-1.5">
        <div class="form-control">
          <label for="name">Name</label>
          <input v-model="form.name" type="text" id="name" />
        </div>
        <div class="form-control">
          <label for="email">Email</label>
          <input v-model="form.email" type="text" id="email" />
        </div>
        <div class="form-control">
          <label for="password">Password</label>
          <input v-model="form.password" type="password" id="password" />
        </div>
        <div class="form-control">
          <label for="role">Role</label>
          <div class="select">
            <select v-model="form.role_id" id="role">
              <option value="" disabled selected>Select Role</option>
              <option v-for="item in roleOptions" :key="item.id" :value="item.id">
                {{ item.name }}
              </option>
            </select>
          </div>
        </div>
      </div>
      <hr />
      <div class="flex justify-end gap-3">
        <button type="button" class="btn plain outlined" @click="closeDialog">
          <span>Cancel</span>
        </button>
        <button type="submit" class="btn">
          <span>Save</span>
        </button>
      </div>
    </form>
  </UiDialog>
</template>
