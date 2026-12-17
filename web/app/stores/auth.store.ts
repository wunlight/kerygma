interface State {
  user: null | UserDTO
}

export const useAuthStore = defineStore('auth', {
  state: (): State => ({
    user: null
  }),

  actions: {
    setUser(dto: UserDTO | null) {
      this.user = dto
    }
  }
})