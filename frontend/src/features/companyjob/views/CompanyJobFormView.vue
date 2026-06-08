<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

import { useAuthStore } from '@/stores/auth'
import { getMyJobPostings, createJobPosting, updateJobPosting, JobPostingError } from '../api'

const props = defineProps({
  jobId: {
    type: String,
    default: null,
  },
})

const authStore = useAuthStore()
const router = useRouter()

const isEditMode = computed(() => Boolean(props.jobId))
const isLoading = ref(isEditMode.value)
const isSaving = ref(false)
const errorMessage = ref('')

const form = reactive({
  jobType: '',
  description: '',
  location: '',
  salary: '',
  workingHours: '',
  requiredSkillsText: '',
})

onMounted(async () => {
  if (!isEditMode.value) return
  const jobs = await getMyJobPostings(authStore.accountId)
  const job = jobs.find((j) => j.id === props.jobId)
  if (!job) {
    errorMessage.value = '対象の求人が見つかりませんでした。'
    isLoading.value = false
    return
  }
  form.jobType = job.jobType
  form.description = job.description
  form.location = job.location
  form.salary = job.conditions?.salary ?? ''
  form.workingHours = job.conditions?.workingHours ?? ''
  form.requiredSkillsText = (job.conditions?.requiredSkills ?? []).join(', ')
  isLoading.value = false
})

async function handleSubmit() {
  errorMessage.value = ''
  isSaving.value = true

  const input = {
    jobType: form.jobType,
    description: form.description,
    location: form.location,
    conditions: {
      salary: form.salary.trim(),
      workingHours: form.workingHours.trim(),
      requiredSkills: form.requiredSkillsText
        .split(',')
        .map((s) => s.trim())
        .filter(Boolean),
    },
  }

  try {
    if (isEditMode.value) {
      await updateJobPosting(authStore.accountId, props.jobId, input)
    } else {
      await createJobPosting(authStore.accountId, input)
    }
    router.push({ name: 'company-jobs' })
  } catch (error) {
    errorMessage.value = error instanceof JobPostingError ? error.message : '保存に失敗しました。'
  } finally {
    isSaving.value = false
  }
}
</script>

<template>
  <div>
    <div class="page-header">
      <h1>{{ isEditMode ? '求人を編集' : '求人を新規登録' }}</h1>
      <RouterLink :to="{ name: 'company-jobs' }" class="btn btn--ghost">求人一覧に戻る</RouterLink>
    </div>

    <p v-if="isLoading" class="muted">読み込み中…</p>

    <form v-else class="card" @submit.prevent="handleSubmit">
      <div class="error-banner" v-if="errorMessage">{{ errorMessage }}</div>

      <div class="form-field">
        <label for="jobType">職種 <span class="muted">必須</span></label>
        <input id="jobType" v-model="form.jobType" type="text" placeholder="例: Webエンジニア（インターン）" />
      </div>
      <div class="form-field">
        <label for="description">業務内容 <span class="muted">必須</span></label>
        <textarea id="description" v-model="form.description" rows="4" placeholder="どのような業務を担当しますか？"></textarea>
      </div>
      <div class="form-field">
        <label for="location">勤務地 <span class="muted">必須</span></label>
        <input id="location" v-model="form.location" type="text" placeholder="例: 東京都（リモート可）" />
      </div>
      <div class="form-field">
        <label for="salary">給与</label>
        <input id="salary" v-model="form.salary" type="text" placeholder="例: 時給1,200円〜" />
      </div>
      <div class="form-field">
        <label for="workingHours">勤務時間</label>
        <input id="workingHours" v-model="form.workingHours" type="text" placeholder="例: 週2日〜、1日4時間〜" />
      </div>
      <div class="form-field">
        <label for="requiredSkills">求めるスキル（カンマ区切り）</label>
        <input id="requiredSkills" v-model="form.requiredSkillsText" type="text" placeholder="例: HTML/CSS, JavaScript" />
      </div>

      <button type="submit" class="btn" :disabled="isSaving">{{ isSaving ? '保存中…' : '保存する' }}</button>
    </form>
  </div>
</template>
