<script setup lang="ts">
const form = defineModel<PermissionForm>({ required: true });
</script>

<template>
  <form class="flex flex-col gap-1.5">
    <div class="form-control">
      <label for="key">Key</label>
      <input v-model="form.key" type="text" id="key" />
    </div>
    <div class="form-control">
      <label for="description">Description</label>
      <input v-model="form.description" type="text" id="description" />
    </div>
  </form>
</template>
