import { describe, expect, it } from 'vitest'

import { searchJobs, getJobDetail, JobNotFoundError } from '../api'

describe('searchJobs (US-S3)', () => {
  it('only returns jobs that are open for applications', async () => {
    const results = await searchJobs({})
    // job-5 is seeded with status "Closed" and must be excluded (business-rules.md §6)
    expect(results.find((job) => job.id === 'job-5')).toBeUndefined()
    expect(results.length).toBeGreaterThan(0)
  })

  it('filters results by keyword across job type and description', async () => {
    const results = await searchJobs({ keyword: 'デザイン' })
    expect(results.length).toBeGreaterThan(0)
    expect(results.every((job) => `${job.jobType} ${job.description}`.includes('デザイン'))).toBe(true)
  })

  it('returns an empty list when no job matches the filters (US-S3 受け入れ基準: 0件メッセージ)', async () => {
    const results = await searchJobs({ keyword: '存在しないキーワードxyz123' })
    expect(results).toEqual([])
  })
})

describe('getJobDetail (US-S5)', () => {
  it('returns job detail including company information for an existing open job', async () => {
    const detail = await getJobDetail('job-1')
    expect(detail.jobType).toBeTruthy()
    expect(detail.company).not.toBeNull()
  })

  it('throws JobNotFoundError for an unknown job id', async () => {
    await expect(getJobDetail('job-does-not-exist')).rejects.toBeInstanceOf(JobNotFoundError)
  })
})
