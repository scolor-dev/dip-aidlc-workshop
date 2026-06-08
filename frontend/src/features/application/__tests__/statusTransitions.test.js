import { describe, expect, it } from 'vitest'

import { updateApplicationStatus, withdrawApplication, InvalidStatusTransitionError } from '../api'
import { notifications as db_notifications } from '@/api/mock/db'

// Seed data (db.js):
//   app-1: studentId sp-1, jobId job-3 (company cp-2 / acc-c2), status InReview
//   app-2: studentId sp-1, jobId job-1 (company cp-1 / acc-c1), status Applied
// Lifecycle (business-rules.md §3): Applied -> InReview -> Offered | Rejected ; Withdrawn from any non-final state by the student

describe('Application status lifecycle (US-C7 / US-S7)', () => {
  it('allows the company to move Applied -> InReview and notifies the student', async () => {
    const before = db_notifications.length

    const updated = await updateApplicationStatus({ accountId: 'acc-c1', applicationId: 'app-2', newStatus: 'InReview' })

    expect(updated.status).toBe('InReview')
    expect(updated.statusHistory.at(-1)).toMatchObject({ fromStatus: 'Applied', toStatus: 'InReview', changedBy: 'Company' })
    expect(db_notifications.length).toBe(before + 1)
    expect(db_notifications[0]).toMatchObject({ targetUserId: 'acc-s1', eventType: 'ApplicationStatusChanged' })
  })

  it('rejects an out-of-order transition (InReview -> Applied is not a valid forward move)', async () => {
    await expect(
      updateApplicationStatus({ accountId: 'acc-c2', applicationId: 'app-1', newStatus: 'Applied' }),
    ).rejects.toBeInstanceOf(InvalidStatusTransitionError)
  })

  it('allows the company to move InReview -> Offered (final state)', async () => {
    const updated = await updateApplicationStatus({ accountId: 'acc-c2', applicationId: 'app-1', newStatus: 'Offered' })
    expect(updated.status).toBe('Offered')
  })

  it('rejects any further transition once the application has reached a final state', async () => {
    await expect(
      updateApplicationStatus({ accountId: 'acc-c2', applicationId: 'app-1', newStatus: 'Rejected' }),
    ).rejects.toBeInstanceOf(InvalidStatusTransitionError)
  })

  it('lets the student withdraw a non-final application at any time (学生主体の辞退)', async () => {
    const withdrawn = await withdrawApplication({ accountId: 'acc-s1', applicationId: 'app-2' })
    expect(withdrawn.status).toBe('Withdrawn')
    expect(withdrawn.statusHistory.at(-1)).toMatchObject({ toStatus: 'Withdrawn', changedBy: 'Student' })
  })

  it('rejects withdrawing an application that already reached a final state', async () => {
    await expect(
      withdrawApplication({ accountId: 'acc-s1', applicationId: 'app-2' }),
    ).rejects.toThrow()
  })
})
