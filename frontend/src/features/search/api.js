import { delay } from '@/api/mock/delay'
import { jobPostings, findCompanyProfileById, findJobPostingById, findStudentProfileByAccountId } from '@/api/mock/db'

export class JobNotFoundError extends Error {}

function toListItem(job) {
  const company = findCompanyProfileById(job.companyId)
  return {
    id: job.id,
    jobType: job.jobType,
    description: job.description,
    location: job.location,
    companyName: company?.companyName ?? '企業情報なし',
    requiredSkills: job.conditions?.requiredSkills ?? [],
  }
}

// Backend API: GET /jobs/search 相当
export async function searchJobs(filters = {}) {
  await delay()

  const keyword = (filters.keyword ?? '').trim().toLowerCase()
  const location = (filters.location ?? '').trim()
  const jobType = (filters.jobType ?? '').trim()

  const results = jobPostings
    .filter((job) => job.status === 'Open')
    .filter((job) => {
      if (!keyword) return true
      const haystack = `${job.jobType} ${job.description}`.toLowerCase()
      return haystack.includes(keyword)
    })
    .filter((job) => !location || job.location.includes(location))
    .filter((job) => !jobType || job.jobType.includes(jobType))
    .map(toListItem)

  return results
}

// Backend API: GET /jobs/{jobId} 相当
export async function getJobDetail(jobId) {
  await delay()

  const job = findJobPostingById(jobId)
  if (!job) {
    throw new JobNotFoundError('指定された求人が見つかりませんでした。')
  }

  const company = findCompanyProfileById(job.companyId)
  return {
    id: job.id,
    jobType: job.jobType,
    description: job.description,
    conditions: job.conditions,
    location: job.location,
    status: job.status,
    company: company
      ? {
          id: company.id,
          companyName: company.companyName,
          businessDescription: company.businessDescription,
          culture: company.culture,
          size: company.size,
        }
      : null,
  }
}

// Backend API: GET /students/me/recommended-jobs 相当
// 質問4の回答B: プロフィールの希望条件・自己紹介/スキルの両方を加味した簡易スコアリング
export async function getRecommendedJobs(accountId) {
  await delay()

  const profile = findStudentProfileByAccountId(accountId)
  const hasEnoughProfile =
    profile && (profile.desiredConditions?.industry || profile.desiredConditions?.jobType || profile.skills?.length)

  if (!hasEnoughProfile) {
    return { items: [], profileIncomplete: true }
  }

  const keywords = [
    profile.desiredConditions?.industry,
    profile.desiredConditions?.jobType,
    profile.desiredConditions?.location,
    profile.selfIntroduction,
    ...(profile.skills ?? []),
  ]
    .filter(Boolean)
    .map((value) => value.toLowerCase())

  const scored = jobPostings
    .filter((job) => job.status === 'Open')
    .map((job) => {
      const haystack = `${job.jobType} ${job.description} ${job.location} ${(job.conditions?.requiredSkills ?? []).join(' ')}`.toLowerCase()
      const score = keywords.reduce((total, keyword) => (haystack.includes(keyword) ? total + 1 : total), 0)
      return { job, score }
    })
    .filter(({ score }) => score > 0)
    .sort((a, b) => b.score - a.score)
    .slice(0, 3)
    .map(({ job }) => toListItem(job))

  return { items: scored, profileIncomplete: false }
}
