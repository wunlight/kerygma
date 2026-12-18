<script setup lang="ts">
definePageMeta({
  layout: 'main',
  middleware: ['auth']
})

const authStore = useAuthStore()
</script>

<template>
  <div class="flex flex-col gap-3 p-3">
    <div class="card-surface flex items-center gap-3 p-3 rounded-md">
      <div class="grid place-content-center size-16 text-slate-700 bg-slate-100 rounded-full">
        <span class="icon-[tabler--user] text-3xl"></span>
      </div>
      <div class="flex flex-col flex-1 overflow-hidden">
        <p class="truncate">{{ authStore.user?.name || 'Unauthorized' }}</p>
        <p class="text-sm text-slate-500">{{ authStore.user?.role_name || '-' }}</p>
      </div>
      <button class="btn danger outlined no-padding">
        <span class="icon-[tabler--logout]"></span>
      </button>
    </div>

    <div class="card-surface flex flex-col p-3 rounded-md divide-y divide-slate-300">
      <div class="flex-1 py-1">
        <button class="btn plain text justify-start w-full">
          <span class="icon-[tabler--user-edit] text-xl"></span>
          <span>Edit Profile</span>
        </button>
      </div>
      <div class="flex-1 py-1">
        <button
          class="btn plain text justify-start w-full"
          @click="navigateTo('/settings/notification')"
        >
          <span class="icon-[tabler--bell] text-xl"></span>
          <span>Notification</span>
        </button>
      </div>
    </div>
  </div>
</template>
