import { describe, expect, it } from 'vitest'

import { isProfileComplete } from '../api'

describe('isProfileComplete', () => {
  it('returns false when profile is missing', () => {
    expect(isProfileComplete(null)).toBe(false)
    expect(isProfileComplete(undefined)).toBe(false)
  })

  it('returns false when any required basic info field is blank', () => {
    expect(isProfileComplete({ basicInfo: { name: '山田 太郎', university: '', grade: '3年' } })).toBe(false)
    expect(isProfileComplete({ basicInfo: { name: '  ', university: '青葉大学', grade: '3年' } })).toBe(false)
  })

  it('returns true when all required basic info fields are filled', () => {
    expect(
      isProfileComplete({ basicInfo: { name: '山田 太郎', university: '青葉大学', grade: '3年' } }),
    ).toBe(true)
  })
})
