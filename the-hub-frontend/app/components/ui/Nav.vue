<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui'

const authStore = useAuthStore()

const logout = () => {
  authStore.logout()
}

const items = computed<DropdownMenuItem[][]>(() => [
  [
    { label: 'Tasks', icon: 'i-lucide-list-todo', to: '/tasks' },
    { label: 'Learning', icon: 'i-lucide-graduation-cap', to: '/learning' },
    { label: 'Settings', icon: 'i-lucide-settings', to: '/settings' }
  ],
  [
    { label: 'Logout', icon: 'i-lucide-log-out', color: 'error', onSelect: logout }
  ]
])
</script>

<template>
  <!-- Top Navigation Bar -->
  <div
    class="fixed top-0 left-0 right-0 bg-surface-light dark:bg-surface-dark backdrop-blur-md border-b border-surface-light dark:border-surface-dark shadow-lg z-50">
    <div class="flex justify-between items-center h-16 px-4 sm:px-6">
      <!-- Logo -->
      <div class="backdrop-blur-sm rounded-full">
        <img src="/logo.svg" alt="Logo" class="h-9 w-9 border rounded-[200px] bg-gray-300" />
      </div>

      <!-- User Dropdown -->
      <UDropdownMenu :items="items" :content="{ align: 'end' }">
        <UButton :label="authStore.user?.name || 'Account'" trailing-icon="i-lucide-chevron-down" color="neutral"
          variant="ghost" />
      </UDropdownMenu>
    </div>
  </div>
</template>
