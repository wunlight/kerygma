<script setup lang="ts">
interface Props {
  data: PermissionDTO;
  isSelected?: boolean;
}
defineProps<Props>();
</script>

<template>
  <div
    class="card-surface flex flex-col p-3 rounded-md transition-all duration-200 hover:-translate-y-1 active:scale-95"
    :class="{ 'text-white bg-blue-500': isSelected }"
  >
    <p class="font-medium">{{ data.description }}</p>
    <p class="line-clamp-2 text-sm" :class="isSelected ? 'text-slate-100' : 'text-slate-500'">
      {{ data.key }}
    </p>
  </div>
</template>
