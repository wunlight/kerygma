type AuthState = 'unknown' | 'authenticated' | 'unauthenticated'

interface State {
  user: null | UserDTO
  status: AuthState
}

export const useAuthStore = defineStore('auth', {
  state: (): State => ({
    user: null,
    status: 'unknown',
  }),

  getters: {
    isAuthenticated: (state) => state.status === 'authenticated',
    isUnauthenticated: (state) => state.status === 'unauthenticated',
    isUnknown: (state) => state.status === 'unknown',
  },

  actions: {
    setUser(dto: UserDTO | null) {
      this.user = dto
    },

    setStatus(newStatus: AuthState) {
      this.status = newStatus
    },
  }
})