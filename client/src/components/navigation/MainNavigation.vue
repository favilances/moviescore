<script setup>
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'

const router = useRouter()
const auth = useAuthStore()
const query = ref('')

const isAuthenticated = computed(() => auth.isAuthenticated)
const initials = computed(() => auth.initials)

const handleSubmit = () => {
  if (!query.value.trim()) return
  router.push({ name: 'discover', query: { q: query.value.trim() } })
  query.value = ''
}

const goToProfile = () => {
  if (!auth.profile?.id) return
  router.push({ name: 'profile', params: { id: auth.profile.id } })
}
</script>

<template>
  <div class="fixed top-6 left-0 right-0 z-50 flex justify-center px-4">
    <header class="flex w-full max-w-5xl items-center justify-between rounded-full border border-white/10 bg-surface/80 px-6 py-3 shadow-2xl backdrop-blur-xl transition-all duration-300 hover:border-white/20 hover:bg-surface/90">
      <!-- Logo -->
      <RouterLink to="/" class="flex items-center gap-2 group">
        <div class="flex h-8 w-8 items-center justify-center rounded-full bg-gradient-to-br from-primary to-secondary text-black font-bold shadow-lg shadow-primary/20 transition-transform group-hover:scale-110">
          M
        </div>
        <span class="hidden text-lg font-bold tracking-tight text-white sm:block font-display">moviescore</span>
      </RouterLink>

      <!-- Search Bar -->
      <form @submit.prevent="handleSubmit" class="relative mx-4 hidden max-w-md flex-1 md:block">
        <div class="relative flex items-center">
          <svg class="absolute left-3 h-4 w-4 text-muted" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
          </svg>
          <input
            v-model="query"
            type="text"
            placeholder="Type to search..."
            class="w-full rounded-full border border-white/5 bg-black/20 py-2 pl-10 pr-12 text-sm text-white placeholder-muted focus:border-primary/50 focus:bg-black/40 focus:outline-none focus:ring-0 transition-all"
          />
          <div class="absolute right-3 flex items-center gap-1 rounded border border-white/10 bg-white/5 px-1.5 py-0.5 text-[10px] font-medium text-muted">
            Ctrl K
          </div>
        </div>
      </form>

      <!-- Right Actions -->
      <div class="flex items-center gap-4">
        <nav v-if="isAuthenticated" class="hidden items-center gap-6 text-sm font-medium text-muted md:flex">
          <RouterLink class="transition hover:text-white" :to="{ name: 'discover' }">Movies</RouterLink>
          <RouterLink class="transition hover:text-white" :to="{ name: 'lists' }">Lists</RouterLink>
        </nav>

        <div v-if="!isAuthenticated" class="flex items-center gap-3">
          <RouterLink class="text-sm font-medium text-muted hover:text-white" :to="{ name: 'login' }">
            Login
          </RouterLink>
          <RouterLink class="rounded-full bg-white px-4 py-1.5 text-sm font-bold text-black transition hover:bg-gray-200" :to="{ name: 'register' }">
            Sign Up
          </RouterLink>
        </div>

        <div v-else class="flex items-center gap-3">
          <button
            class="group relative flex h-9 w-9 items-center justify-center overflow-hidden rounded-full border border-white/10 bg-surface transition hover:border-primary/50"
            @click="goToProfile"
          >
            <img v-if="auth.profile?.avatarUrl" :src="auth.profile.avatarUrl" class="h-full w-full object-cover" />
            <span v-else class="text-sm font-bold text-white">{{ initials }}</span>
          </button>
        </div>
      </div>
    </header>
  </div>
</template>

<style scoped>
.i-carbon-search::before {
  content: '\f491';
}
</style>
