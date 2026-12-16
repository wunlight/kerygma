<script setup lang="ts">
const { data, pending, refresh } = useFetch<RoleDTO[]>("/api/roles", {
  key: "role-list",
  default: () => [],
});
</script>

<template>
  <div class="flex flex-col p-3 h-full">
    <div class="card-surface flex flex-col gap-3 p-3 min-h-0 rounded-md overflow-hidden">
      <div class="flex items-center justify-between">
        <h6 class="font-medium text-xl">Role Manager</h6>
        <button class="btn outlined" @click="navigateTo('/roles/add')">
          <span class="icon-[tabler--plus]"></span>
          <span>Add Role</span>
        </button>
      </div>
      <div class="flex flex-col min-h-0 overflow-auto">
        <table class="table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Label</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <template v-if="data && data.length > 0">
              <tr v-for="item in data" :key="item.id">
                <td>{{ item.name }}</td>
                <td>{{ item.label }}</td>
                <td>
                  <div class="flex justify-end gap-1.5">
                    <button
                      class="btn outlined sm no-padding"
                      @click="navigateTo(`/roles/edit/${item.id}`)"
                    >
                      <span class="icon-[tabler--pencil]"></span>
                    </button>
                    <RoleDeleteDialog :data="item" @success="refresh">
                      <template #trigger="{ openDialog }">
                        <button class="btn danger outlined sm no-padding" @click="openDialog">
                          <span class="icon-[tabler--trash]"></span>
                        </button>
                      </template>
                    </RoleDeleteDialog>
                  </div>
                </td>
              </tr>
            </template>
            <tr v-else>
              <td colspan="3">
                <p v-if="pending" class="py-1.5 text-center text-slate-500">Loading Roles...</p>
                <p v-else class="py-1.5 text-center text-slate-500">No Role Found.</p>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
