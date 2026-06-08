<script setup>
import { onMounted, ref } from 'vue'

import { useAuthStore } from '@/stores/auth'
import { getMyJobPostings, closeJobPosting } from '../api'

const authStore = useAuthStore()

const jobs = ref([])
const isLoading = ref(true)
const closingId = ref(null)
const errorMessage = ref('')

async function load() {
  isLoading.value = true
  jobs.value = await getMyJobPostings(authStore.accountId)
  isLoading.value = false
}

onMounted(load)

async function handleClose(job) {
  errorMessage.value = ''
  if (!window.confirm(`「${job.jobType}」の募集を終了します。学生側の検索結果に表示されなくなります。よろしいですか？`)) {
    return
  }
  closingId.value = job.id
  try {
    await closeJobPosting(authStore.accountId, job.id)
    await load()
  } catch (error) {
    errorMessage.value = error.message ?? '操作に失敗しました。'
  } finally {
    closingId.value = null
  }
}
</script>

<template>
  <div>
    <div class="page-header">
      <h1>求人管理</h1>
      <RouterLink :to="{ name: 'company-job-new' }" class="btn">求人を新規登録</RouterLink>
    </div>

    <div class="error-banner" v-if="errorMessage">{{ errorMessage }}</div>
    <p v-if="isLoading" class="muted">読み込み中…</p>
    <p v-else-if="jobs.length === 0" class="info-banner">まだ求人を登録していません。「求人を新規登録」から始めましょう。</p>

    <div v-else class="list-grid">
      <div v-for="job in jobs" :key="job.id" class="card job-row">
        <div class="page-header" style="margin-bottom: 0.4rem">
          <div>
            <h3 style="margin-bottom: 0.2rem">{{ job.jobType }}</h3>
            <span class="muted">{{ job.location }}</span>
          </div>
          <span class="tag" :class="{ 'tag--closed': job.status === 'Closed' }">
            {{ job.status === 'Open' ? '公開中' : '募集終了' }}
          </span>
        </div>
        <p class="job-row__description">{{ job.description }}</p>
        <div class="job-row__actions">
          <RouterLink class="btn btn--secondary" :to="{ name: 'company-applicants', params: { jobId: job.id } }">
            応募者を見る
          </RouterLink>
          <RouterLink
            v-if="job.status === 'Open'"
            class="btn btn--secondary"
            :to="{ name: 'company-job-edit', params: { jobId: job.id } }"
          >
            編集する
          </RouterLink>
          <button
            v-if="job.status === 'Open'"
            type="button"
            class="btn btn--danger"
            :disabled="closingId === job.id"
            @click="handleClose(job)"
          >
            {{ closingId === job.id ? '処理中…' : '募集を終了する' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tag--closed {
  background: #eceef0;
  color: var(--color-text-muted);
}

.job-row__description {
  color: var(--color-text-muted);
  font-size: 0.85rem;
}

.job-row__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-top: 0.5rem;
}
</style>
