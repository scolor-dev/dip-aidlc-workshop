<script setup>
import { onMounted, ref } from 'vue'

import { useAuthStore } from '@/stores/auth'
import StatusBadge from '../components/StatusBadge.vue'
import ApplicantProfileModal from '../components/ApplicantProfileModal.vue'
import { getApplicantsByJob, updateApplicationStatus, STATUS_LABELS } from '../api'

const props = defineProps({
  jobId: {
    type: String,
    required: true,
  },
})

const authStore = useAuthStore()

const applicants = ref([])
const isLoading = ref(true)
const loadError = ref('')
const updatingId = ref(null)
const selectedStudent = ref(null)

async function load() {
  isLoading.value = true
  loadError.value = ''
  try {
    applicants.value = await getApplicantsByJob({ accountId: authStore.accountId, jobId: props.jobId })
  } catch (error) {
    loadError.value = error.message ?? '応募者一覧の取得に失敗しました。'
  } finally {
    isLoading.value = false
  }
}

onMounted(load)

async function handleStatusChange(application, newStatus) {
  if (!window.confirm(`選考ステータスを「${STATUS_LABELS[newStatus]}」に変更します。よろしいですか？`)) {
    return
  }
  updatingId.value = application.id
  try {
    await updateApplicationStatus({ accountId: authStore.accountId, applicationId: application.id, newStatus })
    await load()
  } catch (error) {
    loadError.value = error.message ?? 'ステータスの更新に失敗しました。'
  } finally {
    updatingId.value = null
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
      <h1>応募者一覧</h1>
      <RouterLink :to="{ name: 'company-jobs' }" class="btn btn--ghost">求人一覧に戻る</RouterLink>
    </div>

    <div class="error-banner" v-if="loadError">{{ loadError }}</div>
    <p v-if="isLoading" class="muted">読み込み中…</p>
    <p v-else-if="applicants.length === 0" class="info-banner">この求人への応募はまだありません。</p>

    <div v-else class="list-grid">
      <div v-for="application in applicants" :key="application.id" class="card applicant-card">
        <div class="page-header" style="margin-bottom: 0.4rem">
          <div>
            <h3 style="margin-bottom: 0.2rem">{{ application.student?.name }}</h3>
            <span class="muted">{{ application.student?.university }} {{ application.student?.grade }}</span>
          </div>
          <StatusBadge :status="application.status" />
        </div>

        <p class="muted">応募日時: {{ formatDateTime(application.appliedAt) }}</p>

        <div class="applicant-card__actions">
          <button type="button" class="btn btn--secondary" @click="selectedStudent = application.student">
            プロフィールを見る
          </button>
          <button
            v-for="nextStatus in application.availableTransitions"
            :key="nextStatus"
            type="button"
            class="btn"
            :disabled="updatingId === application.id"
            @click="handleStatusChange(application, nextStatus)"
          >
            {{ updatingId === application.id ? '処理中…' : `「${STATUS_LABELS[nextStatus]}」に変更` }}
          </button>
          <span v-if="application.availableTransitions.length === 0" class="muted">これ以上ステータスを変更できません</span>
        </div>
      </div>
    </div>

    <ApplicantProfileModal
      v-if="selectedStudent"
      :student="selectedStudent"
      @close="selectedStudent = null"
    />
  </div>
</template>

<style scoped>
.applicant-card__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-top: 0.75rem;
}
</style>
