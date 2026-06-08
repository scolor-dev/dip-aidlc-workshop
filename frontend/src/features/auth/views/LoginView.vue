<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

import { useAuthStore } from '@/stores/auth'
import { login, register, AuthError } from '../api'

const authStore = useAuthStore()
const router = useRouter()

const mode = ref('login') // 'login' | 'register'
const accountType = ref('Student')
const isSubmitting = ref(false)
const errorMessage = ref('')

const form = reactive({
  email: '',
  password: '',
})

function resetMessages() {
  errorMessage.value = ''
}

function switchMode(nextMode) {
  mode.value = nextMode
  resetMessages()
}

async function handleSubmit() {
  resetMessages()

  if (!form.email || !form.password) {
    errorMessage.value = 'メールアドレスとパスワードを入力してください。'
    return
  }

  isSubmitting.value = true
  try {
    const user =
      mode.value === 'login'
        ? await login(form.email, form.password)
        : await register({ email: form.email, password: form.password, accountType: accountType.value })

    authStore.setCurrentUser(user)
    router.push(user.accountType === 'Company' ? { name: 'company-jobs' } : { name: 'student-search' })
  } catch (error) {
    errorMessage.value = error instanceof AuthError ? error.message : '処理に失敗しました。時間をおいて再度お試しください。'
  } finally {
    isSubmitting.value = false
  }
}
</script>

<template>
  <div class="login-page">
    <div class="card login-card">
      <h1>キャリアブリッジ</h1>
      <p class="muted">学生向けインターンマッチングアプリ</p>

      <div class="tabs">
        <button
          type="button"
          class="tab"
          :class="{ 'tab--active': mode === 'login' }"
          @click="switchMode('login')"
        >
          ログイン
        </button>
        <button
          type="button"
          class="tab"
          :class="{ 'tab--active': mode === 'register' }"
          @click="switchMode('register')"
        >
          新規登録
        </button>
      </div>

      <div v-if="mode === 'register'" class="form-field">
        <label>アカウント種別</label>
        <select v-model="accountType">
          <option value="Student">学生として登録</option>
          <option value="Company">企業として登録</option>
        </select>
      </div>

      <div class="error-banner" v-if="errorMessage">{{ errorMessage }}</div>

      <form @submit.prevent="handleSubmit">
        <div class="form-field">
          <label for="email">メールアドレス</label>
          <input id="email" v-model="form.email" type="email" autocomplete="username" placeholder="you@example.com" />
        </div>
        <div class="form-field">
          <label for="password">パスワード</label>
          <input id="password" v-model="form.password" type="password" autocomplete="current-password" placeholder="8文字以上" />
        </div>
        <button type="submit" class="btn" style="width: 100%" :disabled="isSubmitting">
          {{ isSubmitting ? '処理中…' : mode === 'login' ? 'ログイン' : '登録する' }}
        </button>
      </form>

      <div class="info-banner" style="margin-top: 1.25rem">
        <strong>デモ用アカウント</strong><br />
        学生: student1@example.com / password1<br />
        企業: company1@example.com / password1
      </div>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(160deg, var(--color-brand) 0%, var(--color-bg) 60%);
  padding: 1.5rem;
}

.login-card {
  width: 100%;
  max-width: 420px;
}

.tabs {
  display: flex;
  gap: 0.5rem;
  margin: 1rem 0 1.25rem;
}

.tab {
  flex: 1;
  padding: 0.5rem;
  border: 1px solid var(--color-border);
  background: var(--color-bg);
  border-radius: var(--radius);
  cursor: pointer;
  font-size: 0.9rem;
}

.tab--active {
  background: var(--color-brand);
  color: #fff;
  border-color: var(--color-brand);
  font-weight: 600;
}
</style>
