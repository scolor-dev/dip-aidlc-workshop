<script setup>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import { useAuthStore } from '@/stores/auth'
import { getMyNotifications, markAsRead } from '../api'

const authStore = useAuthStore()
const router = useRouter()

const items = ref([])
const isLoading = ref(true)

async function load() {
  isLoading.value = true
  items.value = await getMyNotifications(authStore.accountId)
  isLoading.value = false
}

onMounted(load)

async function handleSelect(notification) {
  if (!notification.isRead) {
    await markAsRead(notification.id)
    notification.isRead = true
  }
  router.push({ name: 'student-applications' })
}

function formatDateTime(value) {
  return new Date(value).toLocaleString('ja-JP', { dateStyle: 'medium', timeStyle: 'short' })
}
</script>

<template>
  <div>
    <div class="page-header">
      <h1>通知</h1>
    </div>

    <p v-if="isLoading" class="muted">読み込み中…</p>
    <p v-else-if="items.length === 0" class="info-banner">通知はまだありません。</p>

    <div v-else class="list-grid">
      <button
        v-for="notification in items"
        :key="notification.id"
        type="button"
        class="card notification-item"
        :class="{ 'notification-item--unread': !notification.isRead }"
        @click="handleSelect(notification)"
      >
        <div class="page-header" style="margin-bottom: 0.3rem">
          <span v-if="!notification.isRead" class="tag notification-item__unread-tag">未読</span>
          <span class="muted">{{ formatDateTime(notification.createdAt) }}</span>
        </div>
        <p style="margin: 0">{{ notification.message }}</p>
      </button>
    </div>
  </div>
</template>

<style scoped>
.notification-item {
  display: block;
  width: 100%;
  text-align: left;
  border: 1px solid var(--color-border);
  cursor: pointer;
  font: inherit;
  color: inherit;
}

.notification-item--unread {
  border-color: var(--color-brand);
  background: #f3f8f5;
}

.notification-item__unread-tag {
  background: var(--color-brand);
  color: #fff;
  border-color: var(--color-brand);
}
</style>
