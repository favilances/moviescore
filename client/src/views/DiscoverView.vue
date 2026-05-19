<script setup>
import { ref, watch, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import MoviePosterCard from '../components/shared/MoviePosterCard.vue'
import { searchMovies } from '../services/movieService'
import { searchProfiles } from '../services/profileService'

const route = useRoute()
const router = useRouter()

const query = ref(route.query.q ?? '')
const isLoading = ref(false)
const error = ref('')
const results = ref([])
const profiles = ref([])

const filters = ref({
  type: 'movie',
  year: 'all',
  sort: 'imdbRating',
})

const filteredResults = computed(() => {
  return results.value.filter((item) => {
    if (filters.value.type !== 'all' && item.Type !== filters.value.type) return false
    if (filters.value.year !== 'all' && !String(item.Year).startsWith(filters.value.year)) return false
    return true
  })
})

const runSearch = async () => {
  const trimmed = query.value.trim()
  if (!trimmed) {
    results.value = []
    return
  }

  isLoading.value = true
  error.value = ''
  try {
    const [moviesResponse, profilesResponse] = await Promise.all([
      searchMovies({ q: trimmed }),
      searchProfiles(trimmed),
    ])
    // API returns { data: { results: [...] } } for movies
    const movieData = moviesResponse.data.data?.results || []
    results.value = movieData.filter(m => m.imdbID)
    profiles.value = profilesResponse.data.data ?? []
  } catch (err) {
    error.value = err.response?.data?.error ?? 'No results found'
    results.value = []
    profiles.value = []
  } finally {
    isLoading.value = false
  }
}

watch(
  () => route.query.q,
  (newQuery) => {
    if (typeof newQuery === 'string') {
      query.value = newQuery
      runSearch()
    }
  },
  { immediate: true }
)

const submitSearch = () => {
  router.replace({ name: 'discover', query: { q: query.value.trim() } })
}

const changeFilter = (key, value) => {
  filters.value[key] = value
}
</script>

<template>
  <section class="space-y-12 pt-32">
  <div class="rounded-3xl border border-white/5 bg-surface/60 p-8 shadow-panel">
      <div class="flex flex-col gap-6 lg:flex-row lg:items-end lg:justify-between">
        <div>
          <h1 class="text-3xl font-semibold text-white">Discover Thousands of Movies & TV Shows</h1>
          <p class="mt-2 max-w-2xl text-sm text-muted">
            Search for movies, TV shows, actors, or directors. Filter by IMDb rating, year, and add to your watchlist.
          </p>
        </div>
        <form @submit.prevent="submitSearch" class="flex w-full max-w-2xl items-center gap-3 rounded-full border border-white/10 bg-background/90 px-6 py-3">
          <svg class="h-5 w-5 text-muted" fill="none" stroke="currentColor" stroke-width="1.5" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" d="m21 21-4.35-4.35m0 0a7.5 7.5 0 1 0-10.61-10.61 7.5 7.5 0 0 0 10.61 10.61Z" />
          </svg>
          <input
            v-model="query"
            class="flex-1 bg-transparent text-sm placeholder:text-muted focus:outline-none"
            placeholder="Search movies, shows, people..."
          />
          <button class="rounded-full bg-primary px-5 py-2 text-sm font-semibold text-white" type="submit">
            Search
          </button>
        </form>
      </div>
      <div class="mt-6 flex flex-wrap gap-3 text-xs">
        <button
          v-for="option in ['all', 'movie', 'series']"
          :key="option"
          :class="[
            'rounded-full border px-4 py-2 transition',
            filters.type === option ? 'border-primary/60 bg-primary/20 text-white' : 'border-white/10 text-muted hover:text-white',
          ]"
          type="button"
          @click="changeFilter('type', option)"
        >
          {{ option === 'all' ? 'All' : option === 'movie' ? 'Movies' : 'TV Series' }}
        </button>
        <button
          v-for="year in ['all', '2024', '2023', '2022', '2010s']"
          :key="year"
          :class="[
            'rounded-full border px-4 py-2 transition',
            filters.year === year ? 'border-primary/60 bg-primary/20 text-white' : 'border-white/10 text-muted hover:text-white',
          ]"
          type="button"
          @click="changeFilter('year', year)"
        >
          {{ year === 'all' ? 'Any Year' : year === '2010s' ? '2010-2019' : year }}
        </button>
      </div>
    </div>

    <div class="rounded-3xl border border-white/5 bg-surface/60 p-8 shadow-panel">
      <header class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 class="text-xl font-semibold text-white">Popular Results</h2>
          <p class="text-sm text-muted">Recommendations sorted by IMDb rating.</p>
        </div>
        <span class="rounded-full border border-white/10 px-4 py-2 text-xs text-muted">
          {{ filteredResults.length }} results
        </span>
      </header>

      <div v-if="error" class="mt-6 rounded-2xl border border-danger/40 bg-danger/10 p-6 text-danger">
        <p>{{ error }}</p>
        <button @click="runSearch" class="mt-2 text-sm underline hover:text-white">Try Again</button>
      </div>

      <div v-else-if="isLoading" class="mt-8 grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
        <div v-for="n in 8" :key="n" class="h-64 animate-pulse rounded-3xl bg-white/10"></div>
      </div>

      <div v-else-if="filteredResults.length === 0" class="mt-10 text-center text-sm text-muted">
        <p>Search results will appear here.</p>
      </div>

      <div v-else class="mt-8 grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
        <MoviePosterCard
          v-for="item in filteredResults"
          :key="item.imdbID"
          :movie="{ 
            title: item.Title, 
            year: item.Year, 
            rating: item.Rating || 'N/A', 
            poster: item.Poster, 
            imdbId: item.imdbID 
          }"
        />
      </div>
    </div>

    <div class="rounded-3xl border border-white/5 bg-surface/60 p-8 shadow-panel">
      <header class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 class="text-xl font-semibold text-white">Community</h2>
          <p class="text-sm text-muted">User profiles matching your search.</p>
        </div>
        <span class="rounded-full border border-white/10 px-4 py-2 text-xs text-muted">{{ profiles.length }} profiles</span>
      </header>

      <div v-if="profiles.length === 0" class="mt-8 text-sm text-muted">
        No matching profiles found.
      </div>
      <div v-else class="mt-8 grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
        <RouterLink
          v-for="profile in profiles"
          :key="profile.id"
          :to="{ name: 'profile', params: { id: profile.id } }"
          class="flex items-center gap-4 rounded-3xl border border-white/10 bg-background/60 p-5 transition hover:border-primary/40 hover:text-white"
        >
          <div class="flex h-12 w-12 items-center justify-center rounded-full bg-primary/20 text-sm font-semibold text-primary">
            {{ profile.displayName.slice(0, 1) }}
          </div>
          <div>
            <p class="text-sm font-semibold text-white">{{ profile.displayName }}</p>
            <p class="text-xs text-muted">{{ profile.watchlist?.length ?? 0 }} watched</p>
          </div>
        </RouterLink>
      </div>
    </div>
  </section>
</template>
