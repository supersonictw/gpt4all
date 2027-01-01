<script setup lang="ts">
defineProps<{ title: string; description?: string }>()
</script>

<template>
  <div class="min-h-0 flex-1 overflow-y-auto">
    <div class="mx-auto w-full max-w-5xl px-4 pb-6 pt-16 md:px-8 md:pb-8 md:pt-16">
      <header class="mb-6 flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0 flex-1">
          <h2 class="text-xl font-semibold tracking-[-0.02em] text-foreground">{{ title }}</h2>
          <p v-if="description" class="mt-2 max-w-2xl text-sm leading-6 text-muted-foreground">
            {{ description }}
          </p>
        </div>
        <div v-if="$slots.actions" class="ml-auto flex shrink-0 items-center gap-2">
          <slot name="actions" />
        </div>
      </header>
      <slot />
    </div>
  </div>
</template>
