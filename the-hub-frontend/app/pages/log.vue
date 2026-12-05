<script setup lang="ts">
useHead({ title: 'Activity Log' })
</script>

<template>
  <div class="p-4 space-y-8">
    <div>
      <h1 class="text-2xl font-bold">Activity Log</h1>
      <p class="text-dimmed">Record what you have been doing so you can analyse it later.</p>
    </div>

    <ActivityLog />
  </div>
</template>
