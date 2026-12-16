<script setup lang="ts">
const form = defineModel<RoleForm>({ required: true });

const { data: permissionOptions } = useFetch<PermissionDTO[]>("/api/permissions", {
  key: "permission-options",
  default: () => [],
});

const isPermissionSelected = (id: string): boolean => {
  if (!form.value.permission_ids || form.value.permission_ids.length <= 0) return false;
  return form.value.permission_ids.includes(id);
};

const removePermission = (id: string) => {
  const pIdx = form.value.permission_ids.findIndex((p) => p === id);
  form.value.permission_ids.splice(pIdx, 1);
};

const addPermission = (id: string) => {
  if (isPermissionSelected(id)) {
    removePermission(id);
    return;
  }
  form.value.permission_ids.push(id);
};
</script>

<template>
  <div class="flex gap-3">
    <div class="form-control">
      <label for="name">Name</label>
      <input v-model="form.name" type="text" id="name" />
    </div>
    <div class="form-control">
      <label for="label">Label</label>
      <input v-model="form.label" type="text" id="label" />
    </div>
    <!-- <div class="form-control">
      <label for="level">Level</label>
      <div class="select">
        <select v-model="form.level" id="level">
          <option value="-1" disabled>Select Level</option>
        </select>
      </div>
    </div> -->
  </div>
  <hr />
  <div class="grid grid-cols-5 gap-3">
    <template v-if="permissionOptions && permissionOptions.length > 0">
      <PermissionSelectableCard
        v-for="item in permissionOptions"
        :key="item.id"
        :data="item"
        :is-selected="isPermissionSelected(item.id)"
        @click="addPermission(item.id)"
      />
    </template>
  </div>
</template>
