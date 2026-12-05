<template>
  <div class="space-y-8">
    <div class="rounded-lg border border-surface-light dark:border-surface-dark p-4">
      <h2 class="mb-3 text-lg font-semibold">Log an activity</h2>
      <ActivityQuickAdd />
    </div>

    <div>
      <h2 class="mb-3 text-lg font-semibold">History</h2>
      <ActivityTimeline />
    </div>

    <ActivityStats />
  </div>
</template>
