<script setup lang="ts">
const authStore = useAuthStore()

const createForm = (): LoginForm => ({
  email: '',
  password: '',
})

const form = ref<LoginForm>(createForm())

const resetForm = () => {
  form.value = createForm()
}

const handleLogin = async () => {
  try {
    const res = await $fetch<UserDTO>('/api/login', {
      method: 'POST',
      body: form.value,
    })
    authStore.setUser(res)
    resetForm()
    navigateTo('/')
  } catch (e) {
    console.error('Failed to login', e)
  }
}
</script>

<template>
  <div class="flex flex-col items-center justify-center p-3 h-full">
    <form @submit.prevent="handleLogin" class="card-surface flex flex-col gap-3 p-3 w-full max-w-80 rounded-md">
      <h6 class="font-medium text-xl">Login</h6>

      <div class="flex flex-col gap-1.5 pt-6 pb-3">
        <div class="form-control">
          <label for="email">Email</label>
          <input v-model="form.email" type="email" id="email" />
        </div>
        <div class="form-control">
          <div class="flex justify-between">
            <label for="password">Password</label>
            <label class="text-blue-500 underline">Forgot Password?</label>
          </div>
          <input v-model="form.password" type="password" id="password" />
        </div>
      </div>

      <button type="submit" class="btn">
        <span>Login</span>
      </button>
    </form>
  </div>
</template>
