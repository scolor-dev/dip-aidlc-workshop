<script setup>
import { useRouter } from 'vue-router'

import { useAuthStore } from '@/stores/auth'
import NotificationBadge from '@/features/notification/components/NotificationBadge.vue'

const authStore = useAuthStore()
const router = useRouter()

const studentLinks = [
  { to: { name: 'student-search' }, label: '求人検索' },
  { to: { name: 'student-applications' }, label: '応募状況' },
  { to: { name: 'student-profile' }, label: 'プロフィール' },
]

const companyLinks = [
  { to: { name: 'company-jobs' }, label: '求人管理' },
  { to: { name: 'company-profile' }, label: '企業プロフィール' },
]

function handleLogout() {
  authStore.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <div class="app-layout">
    <header class="app-header">
      <div class="app-header__brand">キャリアブリッジ</div>
      <nav class="app-header__nav">
        <RouterLink
          v-for="link in authStore.accountType === 'Company' ? companyLinks : studentLinks"
          :key="link.label"
          :to="link.to"
        >
          {{ link.label }}
        </RouterLink>
      </nav>
      <div class="app-header__actions">
        <RouterLink
          v-if="authStore.accountType === 'Student'"
          :to="{ name: 'student-notifications' }"
          class="app-header__notifications"
        >
          通知
          <NotificationBadge />
        </RouterLink>
        <span class="app-header__user">{{ authStore.currentUser?.email }}</span>
        <button type="button" class="btn btn--ghost" @click="handleLogout">ログアウト</button>
      </div>
    </header>
    <main class="app-main">
      <slot />
    </main>
  </div>
</template>

<style scoped>
.app-layout {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
}

.app-header {
  display: flex;
  align-items: center;
  gap: 1.5rem;
  padding: 0.75rem 1.5rem;
  background: var(--color-brand);
  color: #fff;
}

.app-header__brand {
  font-weight: 700;
  font-size: 1.1rem;
}

.app-header__nav {
  display: flex;
  gap: 1rem;
  flex: 1;
}

.app-header__nav a {
  color: #fff;
  opacity: 0.85;
  text-decoration: none;
  font-size: 0.9rem;
}

.app-header__nav a.router-link-active {
  opacity: 1;
  font-weight: 700;
  border-bottom: 2px solid #fff;
}

.app-header__actions {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  font-size: 0.85rem;
}

.app-header__notifications {
  position: relative;
  color: #fff;
  text-decoration: none;
}

.app-main {
  flex: 1;
  padding: 1.5rem;
  max-width: 1080px;
  width: 100%;
  margin: 0 auto;
  box-sizing: border-box;
}
</style>
