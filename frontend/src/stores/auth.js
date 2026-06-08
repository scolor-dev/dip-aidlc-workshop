import { defineStore } from 'pinia'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    currentUser: null, // { accountId, email, accountType }
  }),

  getters: {
    isAuthenticated: (state) => state.currentUser !== null,
    accountType: (state) => state.currentUser?.accountType ?? null,
    accountId: (state) => state.currentUser?.accountId ?? null,
  },

  actions: {
    setCurrentUser(user) {
      this.currentUser = user
    },

    logout() {
      this.currentUser = null
    },
  },
})
