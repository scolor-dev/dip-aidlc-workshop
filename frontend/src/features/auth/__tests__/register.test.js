import { describe, expect, it } from 'vitest'

import { login, register, AuthError } from '../api'

describe('register / login (US-S1, US-C1)', () => {
  it('rejects registration with an email that is already in use', async () => {
    await expect(
      register({ email: 'student1@example.com', password: 'password1', accountType: 'Student' }),
    ).rejects.toBeInstanceOf(AuthError)
  })

  it('rejects registration with an invalid email format', async () => {
    await expect(
      register({ email: 'not-an-email', password: 'password1', accountType: 'Student' }),
    ).rejects.toBeInstanceOf(AuthError)
  })

  it('rejects registration with a too-short password', async () => {
    await expect(
      register({ email: 'newstudent@example.com', password: 'short', accountType: 'Student' }),
    ).rejects.toBeInstanceOf(AuthError)
  })

  it('registers a new student account and allows immediate login', async () => {
    const registered = await register({ email: 'newstudent@example.com', password: 'password1', accountType: 'Student' })
    expect(registered).toMatchObject({ email: 'newstudent@example.com', accountType: 'Student' })

    const loggedIn = await login('newstudent@example.com', 'password1')
    expect(loggedIn.accountId).toBe(registered.accountId)
  })

  it('rejects login with an incorrect password', async () => {
    await expect(login('student1@example.com', 'wrong-password')).rejects.toBeInstanceOf(AuthError)
  })
})
