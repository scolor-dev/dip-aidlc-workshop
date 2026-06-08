import { delay } from '@/api/mock/delay'
import { accounts, findAccountByEmail, generateId, studentProfiles, companyProfiles } from '@/api/mock/db'

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

export class AuthError extends Error {}

// Backend API: POST /auth/login 相当
export async function login(email, password) {
  await delay()

  const account = findAccountByEmail(email)
  if (!account || account.password !== password) {
    throw new AuthError('メールアドレスまたはパスワードが正しくありません。')
  }

  return toUser(account)
}

// Backend API: POST /auth/register 相当
export async function register({ email, password, accountType }) {
  await delay()

  if (!EMAIL_PATTERN.test(email)) {
    throw new AuthError('メールアドレスの形式が正しくありません。')
  }
  if (!password || password.length < 8) {
    throw new AuthError('パスワードは8文字以上で入力してください。')
  }
  if (findAccountByEmail(email)) {
    throw new AuthError('このメールアドレスは既に登録されています。')
  }

  const account = {
    id: generateId('acc'),
    accountType,
    email,
    password,
    createdAt: new Date().toISOString(),
  }
  accounts.push(account)

  if (accountType === 'Student') {
    studentProfiles.push({
      id: generateId('sp'),
      accountId: account.id,
      basicInfo: { name: '', university: '', grade: '' },
      selfIntroduction: '',
      skills: [],
      desiredConditions: { industry: '', jobType: '', location: '' },
      updatedAt: null,
    })
  } else {
    companyProfiles.push({
      id: generateId('cp'),
      accountId: account.id,
      companyName: '',
      businessDescription: '',
      culture: '',
      size: '',
      updatedAt: null,
    })
  }

  return toUser(account)
}

function toUser(account) {
  return {
    accountId: account.id,
    email: account.email,
    accountType: account.accountType,
  }
}
