export default defineNuxtRouteMiddleware(async () => {
  const authStore = useAuthStore()

  if (authStore.isAuthenticated) {
    return
  }

  if (authStore.isUnauthenticated) {
    return navigateTo('/auth/login', { replace: true })
  }

  try {
    const res = await useRequestFetch()<UserDTO>('/api/me', {
      method: 'GET',
      credentials: 'include',
    })
    authStore.setUser(res)
    authStore.setStatus('authenticated')
  } catch (e) {
    authStore.setUser(null)
    authStore.setStatus('unknown')
    return navigateTo('/auth/login', { replace: true })
  }
})
