<script setup>
import { onMounted, reactive, ref } from 'vue'

import { useAuthStore } from '@/stores/auth'
import { getCompanyProfile, saveCompanyProfile, CompanyProfileError } from '../api'

const authStore = useAuthStore()

const isLoading = ref(true)
const isSaving = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const form = reactive({
  companyName: '',
  businessDescription: '',
  culture: '',
  size: '',
})

onMounted(async () => {
  try {
    const profile = await getCompanyProfile(authStore.accountId)
    form.companyName = profile.companyName
    form.businessDescription = profile.businessDescription
    form.culture = profile.culture
    form.size = profile.size
  } catch (error) {
    errorMessage.value = error instanceof CompanyProfileError ? error.message : '取得に失敗しました。'
  } finally {
    isLoading.value = false
  }
})

async function handleSubmit() {
  errorMessage.value = ''
  successMessage.value = ''
  isSaving.value = true
  try {
    await saveCompanyProfile(authStore.accountId, form)
    successMessage.value = '企業プロフィールを保存しました。'
  } catch (error) {
    errorMessage.value = error instanceof CompanyProfileError ? error.message : '保存に失敗しました。'
  } finally {
    isSaving.value = false
  }
}
</script>

<template>
  <div>
    <div class="page-header">
      <h1>企業プロフィール</h1>
    </div>

    <p v-if="isLoading" class="muted">読み込み中…</p>

    <form v-else class="card" @submit.prevent="handleSubmit">
      <div class="error-banner" v-if="errorMessage">{{ errorMessage }}</div>
      <div class="success-banner" v-if="successMessage">{{ successMessage }}</div>

      <div class="form-field">
        <label for="companyName">企業名 <span class="muted">必須</span></label>
        <input id="companyName" v-model="form.companyName" type="text" placeholder="株式会社〇〇" />
      </div>
      <div class="form-field">
        <label for="businessDescription">事業内容</label>
        <textarea id="businessDescription" v-model="form.businessDescription" rows="3" placeholder="どのような事業を展開していますか？"></textarea>
      </div>
      <div class="form-field">
        <label for="culture">社風</label>
        <textarea id="culture" v-model="form.culture" rows="3" placeholder="どのようなチーム・働き方ですか？"></textarea>
      </div>
      <div class="form-field">
        <label for="size">企業規模</label>
        <input id="size" v-model="form.size" type="text" placeholder="例: 従業員 30名" />
      </div>

      <button type="submit" class="btn" :disabled="isSaving">{{ isSaving ? '保存中…' : '保存する' }}</button>
    </form>
  </div>
</template>
