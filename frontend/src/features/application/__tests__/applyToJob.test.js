import { describe, expect, it } from 'vitest'

import { applyToJob, DuplicateApplicationError, ProfileIncompleteError } from '../api'
import { notifications, findCompanyProfileById, findJobPostingById } from '@/api/mock/db'

describe('applyToJob', () => {
  it('creates an application and notifies the company (US-S6 / NewApplicationReceived)', async () => {
    // sp-1 (acc-s1) has a complete profile and has not applied to job-2 yet (seed data: applied to job-1, job-3)
    const before = notifications.length

    const application = await applyToJob({ accountId: 'acc-s1', jobId: 'job-2' })

    expect(application.status).toBe('Applied')
    expect(application.studentId).toBe('sp-1')
    expect(application.jobId).toBe('job-2')
    expect(application.statusHistory).toHaveLength(1)
    expect(application.statusHistory[0]).toMatchObject({ fromStatus: null, toStatus: 'Applied', changedBy: 'Student' })

    const job = findJobPostingById('job-2')
    const company = findCompanyProfileById(job.companyId)
    const newNotification = notifications.find(
      (n) => n.eventType === 'NewApplicationReceived' && n.context.applicationId === application.id,
    )
    expect(notifications.length).toBe(before + 1)
    expect(newNotification.targetUserId).toBe(company.accountId)
  })

  it('rejects a duplicate application for the same job (重複応募禁止)', async () => {
    // Seed data already contains an application from sp-1 (acc-s1) to job-3
    await expect(applyToJob({ accountId: 'acc-s1', jobId: 'job-3' })).rejects.toBeInstanceOf(DuplicateApplicationError)
  })

  it('rejects applying when the student profile is incomplete (US-S6 受け入れ基準)', async () => {
    // sp-2 (acc-s2) has an empty basicInfo in the seed data
    await expect(applyToJob({ accountId: 'acc-s2', jobId: 'job-2' })).rejects.toBeInstanceOf(ProfileIncompleteError)
  })
})
