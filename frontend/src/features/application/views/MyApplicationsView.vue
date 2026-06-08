<script setup>
import { onMounted, ref } from 'vue'

import { useAuthStore } from '@/stores/auth'
import StatusBadge from '../components/StatusBadge.vue'
import { getMyApplications, withdrawApplication, STATUS_LABELS } from '../api'

const authStore = useAuthStore()

const applications = ref([])
const isLoading = ref(true)
const expandedId = ref(null)
const withdrawingId = ref(null)
const errorMessage = ref('')

async function load() {
  isLoading.value = true
  applications.value = await getMyApplications(authStore.accountId)
  isLoading.value = false
}

onMounted(load)

function toggleHistory(applicationId) {
  expandedId.value = expandedId.value === applicationId ? null : applicationId
}

async function handleWithdraw(application) {
  errorMessage.value = ''
  if (!window.confirm(`「${application.jobTitle}」への応募を辞退します。よろしいですか？`)) {
    return
  }
  withdrawingId.value = application.id
  try {
    await withdrawApplication({ accountId: authStore.accountId, applicationId: application.id })
    await load()
  } catch (error) {
    errorMessage.value = error.message ?? '辞退処理に失敗しました。'
  } finally {
    withdrawingId.value = null
  }
}

function formatDateTime(value) {
  if (!value) return '-'
  return new Date(value).toLocaleString('ja-JP', { dateStyle: 'medium', timeStyle: 'short' })
}
</script>

<template>
  <div>
    <div class="page-header">
      <h1>応募状況</h1>
    </div>

    <div class="error-banner" v-if="errorMessage">{{ errorMessage }}</div>

    <p v-if="isLoading" class="muted">読み込み中…</p>
    <p v-else-if="applications.length === 0" class="info-banner">
      まだ応募した求人がありません。<RouterLink :to="{ name: 'student-search' }">求人を探す</RouterLink>
    </p>

    <div v-else class="list-grid">
      <div v-for="application in applications" :key="application.id" class="card application-card">
        <div class="page-header" style="margin-bottom: 0.5rem">
          <div>
            <h3 style="margin-bottom: 0.2rem">{{ application.jobTitle }}</h3>
            <span class="muted">{{ application.companyName }}</span>
          </div>
          <StatusBadge :status="application.status" />
        </div>

        <p class="muted">応募日時: {{ formatDateTime(application.appliedAt) }}</p>

        <div class="application-card__actions">
          <button type="button" class="btn btn--ghost" @click="toggleHistory(application.id)">
            {{ expandedId === application.id ? '履歴を閉じる' : 'ステータス変更履歴を見る' }}
          </button>
          <button
            v-if="application.canWithdraw"
            type="button"
            class="btn btn--danger"
            :disabled="withdrawingId === application.id"
            @click="handleWithdraw(application)"
          >
            {{ withdrawingId === application.id ? '処理中…' : '辞退する' }}
          </button>
        </div>

        <ul v-if="expandedId === application.id" class="history-list">
          <li v-for="(record, index) in application.statusHistory" :key="index">
            {{ record.fromStatus ? `${STATUS_LABELS[record.fromStatus]} → ` : '' }}{{ STATUS_LABELS[record.toStatus] ?? record.toStatus }}
            <span class="muted">（{{ formatDateTime(record.changedAt) }} ／ {{ record.changedBy === 'Company' ? '企業による更新' : '本人による操作' }}）</span>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>

<style scoped>
.application-card__actions {
  display: flex;
  gap: 0.5rem;
  margin-top: 0.75rem;
}

.history-list {
  margin-top: 0.75rem;
  padding-left: 1.2rem;
  font-size: 0.85rem;
}
</style>
