import { delay } from '@/api/mock/delay'
import {
  applications,
  generateId,
  publishNotification,
  findJobPostingById,
  findCompanyProfileById,
  findStudentProfileByAccountId,
  findAccountById,
  studentProfiles,
} from '@/api/mock/db'
import { isProfileComplete } from '@/features/studentprofile/api'

export class DuplicateApplicationError extends Error {}
export class ProfileIncompleteError extends Error {}
export class ApplicationNotFoundError extends Error {}
export class InvalidStatusTransitionError extends Error {}

export const STATUS_LABELS = {
  Applied: '応募済み',
  InReview: '選考中',
  Offered: '内定',
  Rejected: '不採用',
  Withdrawn: '辞退',
}

const FINAL_STATUSES = ['Offered', 'Rejected', 'Withdrawn']

// 企業が選考ステータスを更新できる遷移（US-C7、business-rules.md §3）
const COMPANY_TRANSITIONS = {
  Applied: ['InReview'],
  InReview: ['Offered', 'Rejected'],
}

function findApplication(applicationId) {
  return applications.find((a) => a.id === applicationId) ?? null
}

function studentDisplayName(studentProfile) {
  return studentProfile?.basicInfo?.name?.trim() || '(氏名未登録の学生)'
}

// Backend API: POST /jobs/{jobId}/applications 相当（US-S6）
export async function applyToJob({ accountId, jobId }) {
  await delay()

  const studentProfile = findStudentProfileByAccountId(accountId)
  if (!isProfileComplete(studentProfile)) {
    throw new ProfileIncompleteError('応募する前に、プロフィールの基本情報（氏名・大学名・学年）を入力してください。')
  }

  const job = findJobPostingById(jobId)
  if (!job) {
    throw new ApplicationNotFoundError('対象の求人が見つかりませんでした。')
  }

  const duplicate = applications.find((a) => a.studentId === studentProfile.id && a.jobId === jobId)
  if (duplicate) {
    throw new DuplicateApplicationError('この求人には既に応募済みです。重複して応募することはできません。')
  }

  const now = new Date().toISOString()
  const application = {
    id: generateId('app'),
    studentId: studentProfile.id,
    jobId,
    status: 'Applied',
    statusHistory: [{ fromStatus: null, toStatus: 'Applied', changedAt: now, changedBy: 'Student' }],
    appliedAt: now,
  }
  applications.unshift(application)

  const company = findCompanyProfileById(job.companyId)
  if (company) {
    publishNotification({
      targetUserId: company.accountId,
      eventType: 'NewApplicationReceived',
      context: { applicationId: application.id, jobId, jobTitle: job.jobType, studentName: studentDisplayName(studentProfile) },
    })
  }

  return clone(application)
}

// Backend API: GET /students/me/applications 相当（US-S7）
export async function getMyApplications(accountId) {
  await delay()

  const studentProfile = findStudentProfileByAccountId(accountId)
  if (!studentProfile) return []

  return applications
    .filter((a) => a.studentId === studentProfile.id)
    .map((application) => {
      const job = findJobPostingById(application.jobId)
      const company = job ? findCompanyProfileById(job.companyId) : null
      return {
        ...clone(application),
        jobTitle: job?.jobType ?? '(求人情報なし)',
        companyName: company?.companyName ?? '(企業情報なし)',
        canWithdraw: !FINAL_STATUSES.includes(application.status),
      }
    })
    .sort((a, b) => new Date(b.appliedAt) - new Date(a.appliedAt))
}

// Backend API: PATCH /applications/{applicationId}/withdraw 相当（US-S7、学生主体の辞退）
export async function withdrawApplication({ accountId, applicationId }) {
  await delay()

  const studentProfile = findStudentProfileByAccountId(accountId)
  const application = findApplication(applicationId)
  if (!application || application.studentId !== studentProfile?.id) {
    throw new ApplicationNotFoundError('対象の応募が見つかりませんでした。')
  }
  if (FINAL_STATUSES.includes(application.status)) {
    throw new InvalidStatusTransitionError('既に最終状態となっている応募は辞退できません。')
  }

  applyStatusChange(application, 'Withdrawn', 'Student')
  return clone(application)
}

// Backend API: GET /companies/me/jobs/{jobId}/applicants 相当（US-C5, US-C6）
export async function getApplicantsByJob({ accountId, jobId }) {
  await delay()

  const job = findJobPostingById(jobId)
  if (!job) {
    throw new ApplicationNotFoundError('対象の求人が見つかりませんでした。')
  }
  const company = findCompanyProfileById(job.companyId)
  if (!company || company.accountId !== accountId) {
    throw new ApplicationNotFoundError('この求人の応募者を閲覧する権限がありません。')
  }

  return applications
    .filter((a) => a.jobId === jobId)
    .map((application) => {
      const studentProfile = studentProfiles.find((p) => p.id === application.studentId)
      const studentAccount = studentProfile ? findAccountById(studentProfile.accountId) : null
      return {
        ...clone(application),
        jobTitle: job.jobType,
        student: studentProfile
          ? {
              id: studentProfile.id,
              name: studentDisplayName(studentProfile),
              university: studentProfile.basicInfo?.university ?? '',
              grade: studentProfile.basicInfo?.grade ?? '',
              selfIntroduction: studentProfile.selfIntroduction,
              skills: [...(studentProfile.skills ?? [])],
              desiredConditions: { ...studentProfile.desiredConditions },
              email: studentAccount?.email ?? '',
            }
          : null,
        availableTransitions: availableCompanyTransitions(application.status),
      }
    })
    .sort((a, b) => new Date(b.appliedAt) - new Date(a.appliedAt))
}

function availableCompanyTransitions(currentStatus) {
  return COMPANY_TRANSITIONS[currentStatus] ?? []
}

// Backend API: PATCH /applications/{applicationId}/status 相当（US-C7）
export async function updateApplicationStatus({ accountId, applicationId, newStatus }) {
  await delay()

  const application = findApplication(applicationId)
  if (!application) {
    throw new ApplicationNotFoundError('対象の応募が見つかりませんでした。')
  }

  const job = findJobPostingById(application.jobId)
  const company = job ? findCompanyProfileById(job.companyId) : null
  if (!company || company.accountId !== accountId) {
    throw new ApplicationNotFoundError('この応募のステータスを更新する権限がありません。')
  }

  const allowed = availableCompanyTransitions(application.status)
  if (!allowed.includes(newStatus)) {
    throw new InvalidStatusTransitionError(
      `「${STATUS_LABELS[application.status]}」から「${STATUS_LABELS[newStatus] ?? newStatus}」への変更はできません。`,
    )
  }

  applyStatusChange(application, newStatus, 'Company')

  const studentProfile = studentProfiles.find((p) => p.id === application.studentId)
  if (studentProfile) {
    publishNotification({
      targetUserId: studentProfile.accountId,
      eventType: 'ApplicationStatusChanged',
      context: { applicationId: application.id, jobTitle: job?.jobType ?? '', toStatus: newStatus },
    })
  }

  return clone(application)
}

function applyStatusChange(application, toStatus, changedBy) {
  const now = new Date().toISOString()
  application.statusHistory.push({ fromStatus: application.status, toStatus, changedAt: now, changedBy })
  application.status = toStatus
}

function clone(value) {
  return JSON.parse(JSON.stringify(value))
}
