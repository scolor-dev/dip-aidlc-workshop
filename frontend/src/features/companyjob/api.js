import { delay } from '@/api/mock/delay'
import {
  jobPostings,
  generateId,
  findCompanyProfileByAccountId,
  findJobPostingById,
} from '@/api/mock/db'

export class CompanyProfileError extends Error {}
export class JobPostingError extends Error {}

const REQUIRED_JOB_FIELDS = ['jobType', 'description', 'location']

// Backend API: GET /companies/me/profile 相当
export async function getCompanyProfile(accountId) {
  await delay()
  const profile = findCompanyProfileByAccountId(accountId)
  if (!profile) {
    throw new CompanyProfileError('企業プロフィールが見つかりませんでした。')
  }
  return clone(profile)
}

// Backend API: PUT /companies/me/profile 相当（US-C2）
export async function saveCompanyProfile(accountId, input) {
  await delay()

  if (!input.companyName?.trim()) {
    throw new CompanyProfileError('企業名は必須項目です。')
  }

  const profile = findCompanyProfileByAccountId(accountId)
  if (!profile) {
    throw new CompanyProfileError('企業プロフィールが見つかりませんでした。')
  }

  profile.companyName = input.companyName.trim()
  profile.businessDescription = input.businessDescription ?? ''
  profile.culture = input.culture ?? ''
  profile.size = input.size ?? ''
  profile.updatedAt = new Date().toISOString()

  return clone(profile)
}

// Backend API: GET /companies/me/jobs 相当（US-C3, US-C4）
export async function getMyJobPostings(accountId) {
  await delay()
  const profile = findCompanyProfileByAccountId(accountId)
  if (!profile) return []

  return jobPostings
    .filter((job) => job.companyId === profile.id)
    .map(clone)
    .sort((a, b) => new Date(b.updatedAt) - new Date(a.updatedAt))
}

// Backend API: POST /companies/me/jobs 相当（US-C3）
export async function createJobPosting(accountId, input) {
  await delay()
  validateJobInput(input)

  const profile = findCompanyProfileByAccountId(accountId)
  if (!profile) {
    throw new CompanyProfileError('企業プロフィールが見つかりませんでした。')
  }

  const now = new Date().toISOString()
  const job = {
    id: generateId('job'),
    companyId: profile.id,
    jobType: input.jobType.trim(),
    description: input.description.trim(),
    conditions: { ...input.conditions },
    location: input.location.trim(),
    status: 'Open',
    createdAt: now,
    updatedAt: now,
  }
  jobPostings.unshift(job)
  return clone(job)
}

// Backend API: PUT /companies/me/jobs/{jobId} 相当（US-C4）
export async function updateJobPosting(accountId, jobId, input) {
  await delay()
  validateJobInput(input)

  const job = requireOwnedJob(accountId, jobId)
  job.jobType = input.jobType.trim()
  job.description = input.description.trim()
  job.conditions = { ...input.conditions }
  job.location = input.location.trim()
  job.updatedAt = new Date().toISOString()

  return clone(job)
}

// Backend API: PATCH /companies/me/jobs/{jobId}/close 相当（US-C4 公開停止）
export async function closeJobPosting(accountId, jobId) {
  await delay()

  const job = requireOwnedJob(accountId, jobId)
  job.status = 'Closed'
  job.updatedAt = new Date().toISOString()

  return clone(job)
}

function requireOwnedJob(accountId, jobId) {
  const profile = findCompanyProfileByAccountId(accountId)
  const job = findJobPostingById(jobId)
  if (!profile || !job || job.companyId !== profile.id) {
    throw new JobPostingError('対象の求人が見つからないか、編集する権限がありません。')
  }
  return job
}

function validateJobInput(input) {
  for (const field of REQUIRED_JOB_FIELDS) {
    if (!input[field]?.trim()) {
      throw new JobPostingError('職種・業務内容・勤務地は必須項目です。')
    }
  }
}

function clone(value) {
  return JSON.parse(JSON.stringify(value))
}
