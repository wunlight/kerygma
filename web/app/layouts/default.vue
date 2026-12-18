<script setup lang="ts">
const authStore = useAuthStore()
</script>

<template>
  <div class="flex flex-col h-svh bg-slate-200 overflow-hidden">
    <div class="card-surface hidden xl:flex items-center justify-between p-3">
      <button class="btn plain outlined">
        <span class="icon-[tabler--menu-2]"></span>
      </button>
      <div class="flex items-center gap-3 w-40">
        <div class="shrink-0 grid place-content-center size-9 bg-slate-100 rounded-full">
          <span class="icon-[tabler--user] text-xl"></span>
        </div>
        <div class="flex flex-col overflow-hidden">
          <span class="text-sm truncate">{{ authStore.user?.name || 'Unauthorized' }}</span>
          <span class="text-xs text-slate-500">{{ authStore.user?.role_name || '-' }}</span>
        </div>
      </div>
    </div>
    <div class="flex flex-col h-full">
      <slot />
    </div>
    <div class="card-surface flex xl:hidden justify-center gap-3 px-3 py-1">
      <NuxtLink to="/" v-slot="{ isActive }">
        <button class="btn text lg" :class="isActive ? '' : 'plain'">
          <span class="icon-[tabler--home] text-xl"></span>
        </button>
      </NuxtLink>
      <NuxtLink to="/settings" v-slot="{ isActive }">
        <button class="btn text lg" :class="isActive ? '' : 'plain'">
          <span class="icon-[tabler--settings] text-xl"></span>
        </button>
      </NuxtLink>
    </div>
  </div>
</template>
