<script setup lang="ts">
const route = useRoute();
const id = route.params.id as string | undefined;

const { data: role } = await useFetch<RoleDTO>(`/api/roles/${id}`, {
  key: `role-${id}`,
  immediate: !!id,
});

const createForm = (): RoleForm => ({
  name: "",
  label: "",
  level: -1,
  permission_ids: [],
});

const form = ref<RoleForm>(createForm());

const handleSubmit = async () => {
  try {
    await $fetch(`/api/roles/${id}`, {
      method: "PUT",
      body: form.value,
    });
    navigateTo("/roles");
  } catch (e) {
    console.error("Failed to create role", e);
  }
};

watch(
  role,
  (newRole) => {
    if (!newRole) return;
    form.value = {
      name: newRole.name,
      label: newRole.label,
      level: newRole.level,
      permission_ids: newRole.permission_ids ?? [],
    };
  },
  { immediate: true },
);
</script>

<template>
  <div class="flex flex-col p-3">
    <div class="card-surface flex flex-col gap-3 p-3 rounded-md">
      <div class="flex items-center justify-between">
        <h6 class="font-medium text-xl">Edit Role</h6>
        <div class="flex gap-3">
          <button class="btn plain outlined" @click="navigateTo('/roles')">
            <span>Cancel</span>
          </button>
          <button class="btn" @click="handleSubmit">
            <span>Save Changes</span>
          </button>
        </div>
      </div>
      <hr />
      <RoleForm v-model="form" />
    </div>
  </div>
</template>
