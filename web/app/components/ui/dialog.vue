<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    ignoreEsc?: boolean;
  }>(),
  {
    ignoreEsc: false,
  },
);

const show = defineModel<boolean>({ default: false });

function handleKeydown(event: KeyboardEvent) {
  if (event.key !== "Escape" || props.ignoreEsc) return;
  show.value = false;
}

function bindEscListener() {
  window.addEventListener("keydown", handleKeydown);
}

function unbindEscListener() {
  window.removeEventListener("keydown", handleKeydown);
}

watch(
  [show, () => props.ignoreEsc],
  ([isOpen, isIgnored]) => {
    if (isOpen && !isIgnored) {
      bindEscListener();
    } else if (isOpen) {
      unbindEscListener();
    }
  },
  { immediate: true },
);

onBeforeUnmount(() => {
  unbindEscListener();
});
</script>

<template>
  <Teleport v-if="show" to="body">
    <div
      class="fixed inset-0 z-9998 flex items-center justify-center bg-slate-950/50 backdrop-blur-sm"
    >
      <div class="flex flex-col max-w-[95%] max-h-[80%] overflow-hidden">
        <slot />
      </div>
    </div>
  </Teleport>
</template>
