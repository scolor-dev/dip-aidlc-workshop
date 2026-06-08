<script setup>
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'

import { useAuthStore } from '@/stores/auth'
import { getUnreadCount } from '../api'

const authStore = useAuthStore()
const route = useRoute()

const unreadCount = ref(0)

async function refresh() {
  if (!authStore.accountId) return
  unreadCount.value = await getUnreadCount(authStore.accountId)
}

onMounted(refresh)
watch(() => route.fullPath, refresh)
</script>

<template>
  <span v-if="unreadCount > 0" class="notification-badge">{{ unreadCount }}</span>
</template>

<style scoped>
.notification-badge {
  position: absolute;
  top: -0.4rem;
  right: -0.7rem;
  background: var(--color-danger);
  color: #fff;
  border-radius: 999px;
  font-size: 0.7rem;
  line-height: 1;
  padding: 0.2rem 0.4rem;
  min-width: 1.1rem;
  text-align: center;
}
</style>
