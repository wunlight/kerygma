<script setup lang="ts">
const createForm = (): RoleForm => ({
  name: "",
  label: "",
  level: -1,
  permission_ids: [],
});

const form = ref<RoleForm>(createForm());

const handleSubmit = async () => {
  try {
    await $fetch("/api/roles", {
      method: "POST",
      body: form.value,
    });
    navigateTo("/roles");
  } catch (e) {
    console.error("Failed to create role", e);
  }
};
</script>

<template>
  <div class="flex flex-col p-3">
    <div class="card-surface flex flex-col gap-3 p-3 rounded-md">
      <div class="flex items-center justify-between">
        <h6 class="font-medium text-xl">Add New Role</h6>
        <div class="flex gap-3">
          <button class="btn plain outlined" @click="navigateTo('/roles')">
            <span>Cancel</span>
          </button>
          <button class="btn" @click="handleSubmit">
            <span>Save</span>
          </button>
        </div>
      </div>
      <hr />
      <RoleForm v-model="form" />
    </div>
  </div>
</template>
