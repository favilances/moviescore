<script setup>
import { reactive } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const form = reactive({
  email: '',
  password: '',
})

const handleSubmit = async () => {
  const success = await auth.login(form)
  if (success) {
    router.replace(route.query.redirect ?? { name: 'home' })
  }
}
</script>

<template>
  <div class="pt-32">
    <section class="mx-auto w-full max-w-lg rounded-3xl border border-white/5 bg-surface/60 p-10 shadow-panel">
      <h1 class="text-2xl font-semibold text-white">Tekrar Hoş Geldin</h1>
      <p class="mt-2 text-sm text-muted">Listelerine kaldığın yerden devam et.</p>

      <form class="mt-8 space-y-5" @submit.prevent="handleSubmit">
        <div>
          <label class="text-sm font-medium text-muted">E-posta</label>
          <input
            v-model="form.email"
            class="mt-2 w-full rounded-2xl border border-white/10 bg-background/60 px-4 py-3 text-sm text-white focus:border-primary focus:outline-none"
            placeholder="ornek@mail.com"
            type="email"
          />
        </div>
        <div>
          <label class="text-sm font-medium text-muted">Şifre</label>
          <input
            v-model="form.password"
            class="mt-2 w-full rounded-2xl border border-white/10 bg-background/60 px-4 py-3 text-sm text-white focus:border-primary focus:outline-none"
            placeholder="••••••••"
            type="password"
          />
        </div>

        <button
          class="w-full rounded-full bg-primary py-3 text-sm font-semibold text-white disabled:cursor-not-allowed disabled:bg-primary/40"
          :disabled="auth.loading"
          type="submit"
        >
          {{ auth.loading ? 'Giriş yapılıyor...' : 'Giriş Yap' }}
        </button>

        <p v-if="auth.error" class="rounded-2xl border border-danger/40 bg-danger/10 px-4 py-3 text-sm text-danger">
          {{ auth.error }}
        </p>
      </form>

      <p class="mt-6 text-center text-sm text-muted">
        Hesabın yok mu?
        <RouterLink class="text-primary hover:underline" :to="{ name: 'register' }">Hemen kaydol</RouterLink>
      </p>
    </section>
  </div>
</template>
