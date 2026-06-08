import { delay } from '@/api/mock/delay'
import { findStudentProfileByAccountId } from '@/api/mock/db'

export class ProfileError extends Error {}

const REQUIRED_BASIC_INFO_FIELDS = ['name', 'university', 'grade']

// Backend API: GET /students/me/profile 相当
export async function getMyProfile(accountId) {
  await delay()
  const profile = findStudentProfileByAccountId(accountId)
  if (!profile) {
    throw new ProfileError('プロフィールが見つかりませんでした。')
  }
  return clone(profile)
}

// Backend API: PUT /students/me/profile 相当
export async function saveProfile(accountId, input) {
  await delay()

  for (const field of REQUIRED_BASIC_INFO_FIELDS) {
    if (!input.basicInfo?.[field]?.trim()) {
      throw new ProfileError('氏名・大学名・学年は必須項目です。')
    }
  }

  const profile = findStudentProfileByAccountId(accountId)
  if (!profile) {
    throw new ProfileError('プロフィールが見つかりませんでした。')
  }

  profile.basicInfo = { ...input.basicInfo }
  profile.selfIntroduction = input.selfIntroduction ?? ''
  profile.skills = [...(input.skills ?? [])]
  profile.desiredConditions = { ...input.desiredConditions }
  profile.updatedAt = new Date().toISOString()

  return clone(profile)
}

// US-S6 受け入れ基準: プロフィールが未完成の場合は応募前に入力を促す
export function isProfileComplete(profile) {
  if (!profile) return false
  return REQUIRED_BASIC_INFO_FIELDS.every((field) => Boolean(profile.basicInfo?.[field]?.trim()))
}

function clone(value) {
  return JSON.parse(JSON.stringify(value))
}
