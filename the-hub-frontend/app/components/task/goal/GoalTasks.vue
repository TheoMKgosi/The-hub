<script setup lang="ts">
import { LazyTaskEditModal } from '#components'

interface Task {
  task_id: string
  title: string
  description: string
  due_date?: string
  priority?: number
  status: string
  order: number
}

interface Props {
  goalId: string
}

const props = defineProps<Props>()

const goalStore = useGoalStore()
const toast = useToast()
const tasks = ref<Task[]>([])
const loading = ref(false)
const editingTask = ref<Task | null>(null)
const showDeleteConfirm = ref<string | null>(null)

// Modal state for editing
const overlay = useOverlay()
const modal = overlay.create(LazyTaskEditModal)

const openEdit = (taskId: string) => {

  const editTask = props.taskList.find((t: Task) => t.task_id === taskId) || null

  modal.open({
    task: editTask
  })
}

const showAIRecommendationsModal = ref(false)
const aiRecommendations = ref<any[]>([])
const aiLoading = ref(false)

const fetchTasks = async () => {
  loading.value = true
  try {
    const goalTasks = await goalStore.fetchGoalTasks(props.goalId)
    tasks.value = goalTasks
  } catch (err) {
    console.error('Failed to fetch goal tasks:', err)
  } finally {
    loading.value = false
  }
}

const fetchAIRecommendations = async () => {
  aiLoading.value = true
  showAIRecommendationsModal.value = true
  try {
    const response = await goalStore.fetchGoalTaskRecommendations(props.goalId)
    aiRecommendations.value = response?.recommendations || []
  } catch (err) {
    console.error('Failed to fetch AI recommendations:', err)
    toast.add({ title: "Goal task successs", description: "Failed to get AI recommendation", color: "error" })
    showAIRecommendationsModal.value = false
  } finally {
    aiLoading.value = false
  }
}

const addRecommendationAsTask = async (recommendation: any) => {
  try {
    await goalStore.addTaskToGoal(props.goalId, {
      title: recommendation.title,
      description: recommendation.description,
      priority: recommendation.priority,
    })
    await fetchTasks()
    toast.add({ title: "Goal task success", description: "Task added from AI recommendation", color: "success" })
  } catch (err) {
    console.error('Failed to add recommendation as task:', err)
    toast.add({ title: "Goal task success", description: "Failed to add task", color: "error" })
  }
}

const getPriorityColor = (priority?: number) => {
  if (!priority) return 'text-text-light/60 dark:text-text-dark/60'
  switch (priority) {
    case 1:
    case 2:
      return 'text-green-600 dark:text-green-400'
    case 3:
      return 'text-yellow-600 dark:text-yellow-400'
    case 4:
    case 5:
      return 'text-red-600 dark:text-red-400'
    default:
      return 'text-text-light/60 dark:text-text-dark/60'
  }
}

const getStatusColor = (status: string) => {
  switch (status) {
    case 'completed':
    case 'complete':
      return 'text-green-600 dark:text-green-400'
    case 'in_progress':
      return 'text-blue-600 dark:text-blue-400'
    case 'pending':
      return 'text-yellow-600 dark:text-yellow-400'
    default:
      return 'text-text-light/60 dark:text-text-dark/60'
  }
}

const formatDate = (dateString?: string) => {
  if (!dateString) return null
  const date = new Date(dateString)
  return date.toLocaleDateString() + ' ' + date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}

const editTask = (task: Task) => {
  editingTask.value = task
}

const closeEditForm = () => {
  editingTask.value = null
}

const onTaskUpdated = () => {
  fetchTasks()
}

const toggleComplete = async (task: Task) => {
  try {
    await goalStore.completeGoalTask(props.goalId, task.task_id)
    await fetchTasks()
  } catch (err) {
    console.error('Failed to toggle task completion:', err)
  }
}

const moveTask = async (index: number, direction: -1 | 1) => {
  const target = index + direction
  if (target < 0 || target >= tasks.value.length) return

  const newTasks = [...tasks.value]
    ;[newTasks[index], newTasks[target]] = [newTasks[target], newTasks[index]]

  try {
    await goalStore.reorderGoalTasks(
      props.goalId,
      newTasks.map((t, i) => ({ task_id: t.task_id, order: i }))
    )
    tasks.value = newTasks.map((t, i) => ({ ...t, order: i }))
  } catch (err) {
    // Store already rolled back and toasted
    console.error('Failed to reorder goal tasks:', err)
  }
}

const confirmDelete = (taskId: string) => {
  showDeleteConfirm.value = taskId
}

const cancelDelete = () => {
  showDeleteConfirm.value = null
}

const deleteTask = async (taskId: string) => {
  try {
    await goalStore.deleteGoalTask(props.goalId, taskId)
    showDeleteConfirm.value = null
    await fetchTasks()
    toast.add({
      title: "Goal task success",
      description: "Task deleted",
      color: "success"
    })
  } catch (err) {
    console.error('Failed to delete task:', err)
  }
}

onMounted(() => {
  fetchTasks()
})
</script>

<template>
  <UScrollArea shadow class="p-2">
    <!-- AI Recommendations Modal -->
    <UModal scrollable :dismissible="false" title="AI recommendation">
      <UButton :label="aiLoading ? 'Get AI Task Recommendations ...' : 'Get AI Task Recommendations'" variant="subtle"
        :loading="aiLoading" @click="fetchAIRecommendations" />

      <template #body>
        <AIRecommendationsModal :recommendations="aiRecommendations" :loading="aiLoading"
          @add-task="addRecommendationAsTask" class="p-2" />
      </template>
    </UModal>

    <div class="space-y-3 p-2">
      <div v-if="loading" class="text-sm text-text-light/60 dark:text-text-dark/60">
        Loading tasks...
      </div>

      <div v-else-if="tasks.length === 0" class="text-sm text-text-light/60 dark:text-text-dark/60">
        No tasks added yet
      </div>

      <div v-else class="space-x-3">
        <h2 class="font-medium text-text-light dark:text-text-dark flex items-center gap-2">
          Tasks ({{ tasks.length }})
        </h2>

        <div v-for="(task, idx) in tasks" :key="task.task_id"
          class="bg-surface-light/10 dark:bg-surface-dark/10  border-surface-light/20 dark:border-surface-dark/20 hover:border-surface-light/30 dark:hover:border-surface-dark/30 transition-colors">
          <div v-if="showDeleteConfirm === task.task_id"
            class="bg-red-50/50 dark:bg-red-900/20 rounded-lg p-4 border border-red-200/50 dark:border-red-800/50">
            <p class="text-sm text-red-700 dark:text-red-300 mb-3">
              Are you sure you want to delete "{{ task.title }}"?
            </p>
            <div class="flex gap-2">
              <UButton @click="deleteTask(task.task_id)" variant="outline" color="error" size="sm" label="Delete" />
              <UButton @click="cancelDelete" variant="outline" size="sm" label="Cancel" />
            </div>
          </div>

          <div v-else class="items-start gap-3">
            <button @click="toggleComplete(task)"
              class="flex-shrink-0 w-5 h-5 border-2 border-text-light/40 dark:border-text-dark/40 rounded-full flex items-center justify-center hover:border-primary transition-colors mt-0.5"
              :class="{
                'bg-primary border-primary': task.status === 'completed',
                'bg-surface-light/20 dark:bg-surface-dark/20': task.status !== 'completed'
              }">
              <svg v-if="task.status === 'completed'" class="w-3 h-3 text-white" fill="currentColor"
                viewBox="0 0 20 20">
                <path fill-rule="evenodd"
                  d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                  clip-rule="evenodd" />
              </svg>
            </button>

            <div class="">
              <h5 class="text-sm font-medium leading-tight mb-1" :class="{
                'text-text-light dark:text-text-dark': task.status !== 'completed',
                'text-text-light/60 dark:text-text-dark/60 line-through': task.status === 'completed'
              }">
                {{ task.title }}
              </h5>

              <p v-if="task.description" class="text-xs text-text-light/80 dark:text-text-dark/80 mb-2 line-clamp-2">
                {{ task.description }}
              </p>

              <UBadge variant="soft" color="neutral">Priority: {{ task.priority }}</UBadge>
              <UBadge variant="soft" color="neutral">Status: {{ task.status }}</UBadge>
              <UBadge v-if="task.due_date" variant="soft" color="neutral">Due Date: {{ task.due_date }}</UBadge>

              <div v-if="task.due_date"
                class="text-xs text-text-light/60 dark:text-text-dark/60 mt-1 flex items-center gap-1">
                <svg class="w-3 h-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd"
                    d="M6 2a1 1 0 00-1 1v1H4a2 2 0 00-2 2v10a2 2 0 002 2h12a2 2 0 002-2V6a2 2 0 00-2-2h-1V3a1 1 0 10-2 0v1H7V3a1 1 0 00-1-1zm0 5a1 1 0 000 2h8a1 1 0 100-2H6z"
                    clip-rule="evenodd" />
                </svg>
                Due: {{ formatDate(task.due_date) }}
              </div>
            </div>

            <div class="flex items-center gap-1">
              <UButton @click="moveTask(idx, -1)" variant="outline" size="sm"
                class="p-1.5 hover:bg-surface-light/30 dark:hover:bg-surface-dark/30" label="Move task up"
                icon="i-lucide-chevron-up" :disabled="idx === 0" />

              <UButton @click="moveTask(idx, 1)" variant="outline" size="sm"
                class="p-1.5 hover:bg-surface-light/30 dark:hover:bg-surface-dark/30" label="Move task down"
                icon="i-lucide-chevron-down" :disabled="idx === tasks.length - 1" />

              <UButton @click="editTask(task)" variant="outline" size="sm"
                class="p-1.5 hover:bg-surface-light/30 dark:hover:bg-surface-dark/30" label="Edit task"
                icon="i-lucide-square-pen" />

              <UButton @click="confirmDelete(task.task_id)" variant="outline" size="sm" color="error"
                class="p-1.5 hover:bg-red-100 dark:hover:bg-red-900/30" label="Delete task" icon="i-lucide-trash-2" />
            </div>
          </div>
        </div>
      </div>

    </div>
  </UScrollArea>
</template>
