<script setup>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import { useAuthStore } from '@/stores/auth'
import { getMyProfile, isProfileComplete } from '@/features/studentprofile/api'
import { applyToJob, DuplicateApplicationError, ProfileIncompleteError } from '@/features/application/api'
import { getJobDetail, JobNotFoundError } from '../api'

const props = defineProps({
  jobId: {
    type: String,
    required: true,
  },
})

const authStore = useAuthStore()
const router = useRouter()

const job = ref(null)
const isLoading = ref(true)
const loadError = ref('')

const isApplying = ref(false)
const applyError = ref('')
const applySuccess = ref(false)

onMounted(async () => {
  try {
    job.value = await getJobDetail(props.jobId)
  } catch (error) {
    loadError.value = error instanceof JobNotFoundError ? error.message : '求人情報の取得に失敗しました。'
  } finally {
    isLoading.value = false
  }
})

async function handleApply() {
  applyError.value = ''
  isApplying.value = true
  try {
    const profile = await getMyProfile(authStore.accountId)
    if (!isProfileComplete(profile)) {
      throw new ProfileIncompleteError('応募する前に、プロフィールの基本情報（氏名・大学名・学年）を入力してください。')
    }

    await applyToJob({ accountId: authStore.accountId, jobId: props.jobId })
    applySuccess.value = true
  } catch (error) {
    if (error instanceof ProfileIncompleteError) {
      applyError.value = error.message
    } else if (error instanceof DuplicateApplicationError) {
      applyError.value = error.message
    } else {
      applyError.value = '応募処理に失敗しました。時間をおいて再度お試しください。'
    }
  } finally {
    isApplying.value = false
  }
}

function goToApplications() {
  router.push({ name: 'student-applications' })
}

function goToProfile() {
  router.push({ name: 'student-profile' })
}
</script>

<template>
  <div>
    <p v-if="isLoading" class="muted">読み込み中…</p>
    <div v-else-if="loadError" class="error-banner">{{ loadError }}</div>

    <div v-else class="job-detail">
      <div class="page-header">
        <h1>{{ job.jobType }}</h1>
        <span class="tag">{{ job.location }}</span>
      </div>

      <section class="card" style="margin-bottom: 1rem">
        <h2>業務内容</h2>
        <p>{{ job.description }}</p>

        <h2>条件</h2>
        <ul>
          <li v-if="job.conditions?.salary">給与: {{ job.conditions.salary }}</li>
          <li v-if="job.conditions?.workingHours">勤務時間: {{ job.conditions.workingHours }}</li>
        </ul>
        <div v-if="job.conditions?.requiredSkills?.length">
          <span v-for="skill in job.conditions.requiredSkills" :key="skill" class="tag">{{ skill }}</span>
        </div>
      </section>

      <section class="card" v-if="job.company" style="margin-bottom: 1rem">
        <h2>企業情報</h2>
        <h3>{{ job.company.companyName }}</h3>
        <p>{{ job.company.businessDescription }}</p>
        <p class="muted" v-if="job.company.culture">社風: {{ job.company.culture }}</p>
        <p class="muted" v-if="job.company.size">{{ job.company.size }}</p>
      </section>

      <section class="card">
        <h2>この求人に応募する</h2>

        <div v-if="applySuccess" class="success-banner">
          応募が完了しました。応募状況は「応募状況」ページから確認できます。
          <div style="margin-top: 0.5rem">
            <button type="button" class="btn btn--secondary" @click="goToApplications">応募状況を見る</button>
          </div>
        </div>

        <template v-else>
          <div v-if="applyError" class="error-banner">
            {{ applyError }}
            <div v-if="applyError.includes('プロフィール')" style="margin-top: 0.5rem">
              <button type="button" class="btn btn--secondary" @click="goToProfile">プロフィールを編集する</button>
            </div>
          </div>
          <button type="button" class="btn" :disabled="isApplying" @click="handleApply">
            {{ isApplying ? '送信中…' : 'この求人に応募する' }}
          </button>
        </template>
      </section>
    </div>
  </div>
</template>
