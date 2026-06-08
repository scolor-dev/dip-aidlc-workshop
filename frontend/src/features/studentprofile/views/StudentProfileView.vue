<script setup>
import { onMounted, reactive, ref } from 'vue'

import { useAuthStore } from '@/stores/auth'
import SkillTagInput from '../components/SkillTagInput.vue'
import { getMyProfile, saveProfile, ProfileError } from '../api'

const authStore = useAuthStore()

const isLoading = ref(true)
const isSaving = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const form = reactive({
  basicInfo: { name: '', university: '', grade: '' },
  selfIntroduction: '',
  skills: [],
  desiredConditions: { industry: '', jobType: '', location: '' },
})

onMounted(async () => {
  try {
    const profile = await getMyProfile(authStore.accountId)
    form.basicInfo = { ...profile.basicInfo }
    form.selfIntroduction = profile.selfIntroduction
    form.skills = [...profile.skills]
    form.desiredConditions = { ...profile.desiredConditions }
  } catch (error) {
    errorMessage.value = error instanceof ProfileError ? error.message : 'プロフィールの取得に失敗しました。'
  } finally {
    isLoading.value = false
  }
})

async function handleSubmit() {
  errorMessage.value = ''
  successMessage.value = ''
  isSaving.value = true
  try {
    await saveProfile(authStore.accountId, form)
    successMessage.value = 'プロフィールを保存しました。'
  } catch (error) {
    errorMessage.value = error instanceof ProfileError ? error.message : '保存に失敗しました。'
  } finally {
    isSaving.value = false
  }
}
</script>

<template>
  <div>
    <div class="page-header">
      <h1>プロフィール</h1>
    </div>

    <p v-if="isLoading" class="muted">読み込み中…</p>

    <form v-else class="card" @submit.prevent="handleSubmit">
      <div class="error-banner" v-if="errorMessage">{{ errorMessage }}</div>
      <div class="success-banner" v-if="successMessage">{{ successMessage }}</div>

      <h2>基本情報</h2>
      <div class="form-field">
        <label for="name">氏名 <span class="muted">必須</span></label>
        <input id="name" v-model="form.basicInfo.name" type="text" placeholder="山田 太郎" />
      </div>
      <div class="form-field">
        <label for="university">大学名 <span class="muted">必須</span></label>
        <input id="university" v-model="form.basicInfo.university" type="text" placeholder="〇〇大学" />
      </div>
      <div class="form-field">
        <label for="grade">学年 <span class="muted">必須</span></label>
        <input id="grade" v-model="form.basicInfo.grade" type="text" placeholder="3年" />
      </div>

      <h2>自己紹介</h2>
      <div class="form-field">
        <label for="intro">自己紹介文</label>
        <textarea id="intro" v-model="form.selfIntroduction" rows="4" placeholder="興味のある分野や、これまでの経験について書いてみましょう"></textarea>
      </div>

      <h2>スキル・経験</h2>
      <SkillTagInput v-model="form.skills" />

      <h2>希望条件</h2>
      <div class="form-field">
        <label for="industry">希望業界</label>
        <input id="industry" v-model="form.desiredConditions.industry" type="text" placeholder="IT・Web" />
      </div>
      <div class="form-field">
        <label for="jobType">希望職種</label>
        <input id="jobType" v-model="form.desiredConditions.jobType" type="text" placeholder="エンジニア" />
      </div>
      <div class="form-field">
        <label for="location">希望勤務地</label>
        <input id="location" v-model="form.desiredConditions.location" type="text" placeholder="東京" />
      </div>

      <button type="submit" class="btn" :disabled="isSaving">{{ isSaving ? '保存中…' : '保存する' }}</button>
    </form>
  </div>
</template>
