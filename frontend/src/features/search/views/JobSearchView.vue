<script setup>
import { onMounted, reactive, ref } from 'vue'

import { useAuthStore } from '@/stores/auth'
import JobCard from '../components/JobCard.vue'
import { searchJobs, getRecommendedJobs } from '../api'

const authStore = useAuthStore()

const filters = reactive({ keyword: '', location: '', jobType: '' })
const results = ref([])
const isSearching = ref(false)
const hasSearched = ref(false)

const recommended = ref([])
const isProfileIncomplete = ref(false)
const isLoadingRecommendations = ref(true)

async function runSearch() {
  isSearching.value = true
  hasSearched.value = true
  try {
    results.value = await searchJobs({ ...filters })
  } finally {
    isSearching.value = false
  }
}

async function loadRecommendations() {
  isLoadingRecommendations.value = true
  try {
    const { items, profileIncomplete } = await getRecommendedJobs(authStore.accountId)
    recommended.value = items
    isProfileIncomplete.value = profileIncomplete
  } finally {
    isLoadingRecommendations.value = false
  }
}

onMounted(() => {
  runSearch()
  loadRecommendations()
})
</script>

<template>
  <div>
    <div class="page-header">
      <h1>求人を探す</h1>
    </div>

    <section class="card" style="margin-bottom: 1.5rem">
      <h2>おすすめ求人</h2>
      <p v-if="isLoadingRecommendations" class="muted">読み込み中…</p>
      <p v-else-if="isProfileIncomplete" class="info-banner">
        プロフィールの希望条件やスキルを入力すると、あなたに合った求人をおすすめできます。
        <RouterLink :to="{ name: 'student-profile' }">プロフィールを編集する</RouterLink>
      </p>
      <p v-else-if="recommended.length === 0" class="muted">現在、おすすめできる求人が見つかりませんでした。</p>
      <div v-else class="list-grid" style="grid-template-columns: repeat(auto-fill, minmax(260px, 1fr))">
        <JobCard v-for="job in recommended" :key="job.id" :job="job" />
      </div>
    </section>

    <section class="card" style="margin-bottom: 1.5rem">
      <h2>条件で探す</h2>
      <form class="search-form" @submit.prevent="runSearch">
        <div class="form-field">
          <label for="keyword">キーワード</label>
          <input id="keyword" v-model="filters.keyword" type="text" placeholder="例: フロントエンド、デザイン" />
        </div>
        <div class="form-field">
          <label for="jobType">職種</label>
          <input id="jobType" v-model="filters.jobType" type="text" placeholder="例: エンジニア" />
        </div>
        <div class="form-field">
          <label for="location">勤務地</label>
          <input id="location" v-model="filters.location" type="text" placeholder="例: 東京" />
        </div>
        <button type="submit" class="btn" :disabled="isSearching">{{ isSearching ? '検索中…' : '検索する' }}</button>
      </form>
    </section>

    <section>
      <h2>検索結果</h2>
      <p v-if="isSearching" class="muted">検索中…</p>
      <p v-else-if="hasSearched && results.length === 0" class="info-banner">
        条件に一致する求人が見つかりませんでした。検索条件を変えてお試しください。
      </p>
      <div v-else class="list-grid" style="grid-template-columns: repeat(auto-fill, minmax(260px, 1fr))">
        <JobCard v-for="job in results" :key="job.id" :job="job" />
      </div>
    </section>
  </div>
</template>

<style scoped>
.search-form {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 0.75rem;
  align-items: end;
}

.search-form .btn {
  height: 2.5rem;
}
</style>
