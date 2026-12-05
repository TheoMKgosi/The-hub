<script setup lang="ts">
// Initialize dark mode composable
const { isDark } = useDarkMode()

// Global keyboard shortcuts (nav, task management, command palette, help)
const { commandPaletteOpen, closeCommandPalette } = useKeyboardShortcuts()

// Watch for system theme changes
onMounted(() => {
  const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
  const handleChange = () => {
    // The composable will handle system theme changes automatically
    // This is just to ensure consistency
    if (localStorage.getItem('theme') === 'system') {
      document.documentElement.classList.toggle('dark', mediaQuery.matches)
    }
  }

  mediaQuery.addEventListener('change', handleChange)

  // Cleanup
  onUnmounted(() => {
    mediaQuery.removeEventListener('change', handleChange)
  })
})
</script>
<template>
  <div class="min-h-screen bg-background-light dark:bg-background-dark">
    <Nav />
    <div class="flex-1 pt-16 min-h-[calc(100vh-4rem)]">
      <slot />
    </div>

    <CommandPalette :is-open="commandPaletteOpen" @close="closeCommandPalette" />
    <ShortcutHelpModal />
  </div>
</template>
