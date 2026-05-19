<script setup>
import { onMounted, ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { fetchProfile } from '../services/profileService'
import MoviePosterCard from '../components/shared/MoviePosterCard.vue'
import { useAuthStore } from '../stores/auth'

const props = defineProps({
  id: {
    type: String,
    required: true,
  },
})

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const profile = ref(null)
const isLoading = ref(true)
const error = ref('')

const isOwnProfile = computed(() => auth.profile?.id === props.id)
const averageRating = computed(() => {
  return profile.value?.average_rating ? profile.value.average_rating.toFixed(1) : '0.0'
})

const loadProfile = async (userId) => {
  isLoading.value = true
  error.value = ''
  try {
    const { data } = await fetchProfile(userId)
    if (data && data.data) {
      profile.value = data.data
    } else {
      error.value = 'Profile data missing or invalid.'
    }
  } catch (err) {
    error.value = err.response?.data?.error ?? 'Profile not found'
  } finally {
    isLoading.value = false
  }
}

onMounted(() => loadProfile(props.id))

watch(
  () => route.params.id,
  (val) => {
    if (typeof val === 'string') {
      loadProfile(val)
    }
  }
)

const startConversation = () => {
  router.push({ name: 'messages', query: { with: props.id } })
}
</script>

<template>
  <section v-if="isLoading" class="grid gap-10 lg:grid-cols-3 pt-32">
    <div class="h-72 animate-pulse rounded-3xl bg-white/10 flex items-center justify-center text-muted">Loading Profile...</div>
    <div class="h-72 animate-pulse rounded-3xl bg-white/10 lg:col-span-2"></div>
  </section>

  <section v-else-if="profile" class="grid gap-10 lg:grid-cols-3 pt-32">
    <aside class="flex flex-col gap-6 rounded-3xl border border-white/5 bg-surface/60 p-8 shadow-panel">
      <div class="flex items-start gap-4">
        <div class="flex h-20 w-20 items-center justify-center rounded-full bg-primary/20 text-2xl font-semibold text-primary">
          {{ profile.displayName.slice(0, 1) }}
        </div>
        <div>
          <h1 class="text-2xl font-semibold text-white">{{ profile.displayName }}</h1>
          <p class="text-sm text-muted">Movie Buff</p>
          <p class="mt-2 text-xs text-muted">{{ profile.bio || 'No bio yet.' }}</p>
        </div>
      </div>
      <div class="grid grid-cols-3 gap-3 text-center text-xs text-muted">
        <div class="rounded-2xl border border-white/10 bg-background/60 p-4">
          <p class="text-2xl font-semibold text-white">{{ profile.watchlist?.length ?? 0 }}</p>
          <p>Watched</p>
        </div>
        <div class="rounded-2xl border border-white/10 bg-background/60 p-4">
          <p class="text-2xl font-semibold text-white">{{ profile.comments?.length ?? 0 }}</p>
          <p>Comments</p>
        </div>
        <div class="rounded-2xl border border-white/10 bg-background/60 p-4">
          <p class="text-2xl font-semibold text-white">{{ averageRating }}</p>
          <p>Avg. Rating</p>
        </div>
      </div>
      <div class="flex flex-col gap-3 text-sm">
        <button
          v-if="!isOwnProfile"
          class="rounded-full bg-primary px-5 py-2 text-sm font-semibold text-white"
          type="button"
          @click="startConversation"
        >
          Send Message
        </button>
        <RouterLink
          v-else
          class="rounded-full border border-white/10 px-5 py-2 text-sm text-muted hover:text-white"
          :to="{ name: 'lists' }"
        >
          Edit Profile
        </RouterLink>
      </div>
    </aside>

    <div class="lg:col-span-2 space-y-8">
      <section class="rounded-3xl border border-white/5 bg-surface/60 p-8 shadow-panel">
        <header class="flex items-center justify-between">
          <div>
            <h2 class="text-xl font-semibold text-white">Watchlist</h2>
            <p class="text-sm text-muted">Recently watched movies.</p>
          </div>
          <span class="rounded-full border border-white/10 px-4 py-2 text-xs text-muted">{{ profile.watchlist?.length ?? 0 }} items</span>
        </header>
        <div v-if="!profile.watchlist?.length" class="mt-8 text-sm text-muted">No items yet.</div>
        <div v-else class="mt-6 grid gap-6 sm:grid-cols-2">
          <article
            v-for="movie in profile.watchlist"
            :key="movie.imdbId"
            class="flex gap-4 rounded-3xl border border-white/10 bg-background/60 p-5"
          >
            <img :alt="movie.title" :src="movie.posterUrl" class="h-28 w-20 rounded-2xl object-cover" />
            <div>
              <h3 class="text-sm font-semibold text-white">{{ movie.title }}</h3>
              <p class="text-xs text-muted">{{ movie.year }}</p>
              <p class="mt-2 text-xs text-muted">Rating: {{ movie.rating }}/10</p>
            </div>
          </article>
        </div>
      </section>

      <section class="rounded-3xl border border-white/5 bg-surface/60 p-8 shadow-panel">
        <header class="flex items-center justify-between">
          <div>
            <h2 class="text-xl font-semibold text-white">Pinned</h2>
            <p class="text-sm text-muted">Movies pinned to profile showcase.</p>
          </div>
        </header>
        <div v-if="!profile.pinned?.length" class="mt-8 text-sm text-muted">No pinned movies.</div>
        <div v-else class="mt-6 flex gap-6 overflow-x-auto pb-4">
          <MoviePosterCard
            v-for="movie in profile.pinned"
            :key="movie.imdbId"
            :highlight="true"
            :movie="{ title: movie.title, poster: movie.posterUrl, rating: '⭐', year: '', imdbId: movie.imdbId }"
          />
        </div>
      </section>

      <section class="rounded-3xl border border-white/5 bg-surface/60 p-8 shadow-panel">
        <header class="flex items-center justify-between">
          <div>
            <h2 class="text-xl font-semibold text-white">My Comments</h2>
            <p class="text-sm text-muted">Comments on movies.</p>
          </div>
          <span class="rounded-full border border-white/10 px-4 py-2 text-xs text-muted">{{ profile.comments?.length ?? 0 }} comments</span>
        </header>
        <div v-if="!profile.comments?.length" class="mt-8 text-sm text-muted">No comments yet.</div>
        <div v-else class="mt-6 space-y-6">
          <article
            v-for="comment in profile.comments"
            :key="comment.id"
            class="rounded-3xl border border-white/10 bg-background/60 p-6"
          >
            <div class="flex items-center justify-between mb-4">
               <RouterLink :to="{ name: 'movie', params: { imdbId: comment.imdbId } }" class="text-sm font-semibold text-primary hover:underline">
                  Go to Movie Page
               </RouterLink>
               <div class="flex items-center gap-2">
                  <span class="text-yellow-500">★</span>
                  <span class="text-white font-bold">{{ comment.rating }}</span>
               </div>
            </div>
            <p class="text-sm text-gray-300">{{ comment.content }}</p>
            <p class="mt-4 text-xs text-muted">{{ new Date(comment.createdAt).toLocaleDateString('en-US') }}</p>
          </article>
        </div>
      </section>
    </div>
  </section>

  <section v-else class="rounded-3xl border border-danger/40 bg-danger/10 p-10 text-danger">
    <h3 class="text-lg font-bold mb-2">An Error Occurred</h3>
    <p>{{ error || 'Unknown error.' }}</p>
    <button @click="loadProfile(props.id)" class="mt-4 px-4 py-2 bg-danger/20 hover:bg-danger/30 rounded-lg text-sm transition">
      Try Again
    </button>
  </section>
</template>
