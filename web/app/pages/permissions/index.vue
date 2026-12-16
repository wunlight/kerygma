<script setup lang="ts">
const { data, pending, refresh } = useFetch<PermissionDTO[]>("/api/permissions", {
  key: "permission-list",
  default: () => [],
});
</script>

<template>
  <div class="flex flex-col p-3 h-full">
    <div class="card-surface flex flex-col gap-3 p-3 min-h-0 rounded-md overflow-hidden">
      <div class="flex items-center justify-between">
        <h6 class="font-medium text-xl">Permission Manager</h6>
        <PermissionCreateDialog @success="refresh">
          <template #trigger="{ openDialog }">
            <button class="btn outlined" @click="openDialog">
              <span class="icon-[tabler--plus]"></span>
              <span>Add Permission</span>
            </button>
          </template>
        </PermissionCreateDialog>
      </div>
      <div class="flex flex-col min-h-0 overflow-auto">
        <table class="table">
          <thead>
            <tr>
              <th>Key</th>
              <th>Description</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <template v-if="data && data.length > 0">
              <tr v-for="item in data" :key="item.id">
                <td>{{ item.key }}</td>
                <td>{{ item.description }}</td>
                <td>
                  <div class="flex justify-end gap-1.5">
                    <PermissionUpdateDialog :data="item" @success="refresh">
                      <template #trigger="{ openDialog }">
                        <button class="btn outlined sm no-padding" @click="openDialog">
                          <span class="icon-[tabler--pencil]"></span>
                        </button>
                      </template>
                    </PermissionUpdateDialog>
                    <PermissionDeleteDialog :data="item" @success="refresh">
                      <template #trigger="{ openDialog }">
                        <button class="btn danger outlined sm no-padding" @click="openDialog">
                          <span class="icon-[tabler--trash]"></span>
                        </button>
                      </template>
                    </PermissionDeleteDialog>
                  </div>
                </td>
              </tr>
            </template>
            <tr v-else>
              <td colspan="3">
                <p v-if="pending" class="py-1.5 text-center text-slate-500">
                  Loading Permissions...
                </p>
                <p v-else class="py-1.5 text-center text-slate-500">No Permission Found.</p>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
