<script setup>
import { ref, onMounted } from 'vue'
import MoviePosterCard from '../components/shared/MoviePosterCard.vue'
import { discoverMovies } from '../services/movieService'

const trendingMovies = ref([])
const loading = ref(true)

onMounted(async () => {
  try {
    const response = await discoverMovies()
    // API returns { data: { results: [...] } }
    const data = response.data.data?.results || []
    // Filter out items without IDs to prevent crashes
    trendingMovies.value = data.filter(m => m.imdbID)
  } catch (error) {
    console.error('Failed to fetch trending movies:', error)
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="space-y-24 pb-20">
    <!-- Hero Section -->
    <section class="relative flex min-h-[80vh] flex-col items-center justify-center py-20 text-center overflow-hidden">
      <!-- Background Glow -->
      <div class="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[800px] h-[800px] bg-orange-500/20 blur-[150px] rounded-full -z-10"></div>
      
      <h1 class="max-w-5xl text-6xl font-black leading-tight tracking-tight text-white md:text-8xl lg:text-9xl font-display">
        moviescore
      </h1>
      
      <p class="mt-6 max-w-2xl text-xl text-gray-400 md:text-2xl font-light">
        Discover your next favorite movie with AI-powered recommendations.
      </p>
      
      <div class="mt-12 flex flex-wrap justify-center gap-4">
        <RouterLink
          :to="{ name: 'discover' }"
          class="group relative inline-flex items-center gap-2 overflow-hidden rounded-full bg-white px-10 py-4 text-base font-bold text-black transition-all hover:scale-105 hover:bg-gray-200"
        >
          <span>Start Exploring</span>
          <svg class="h-5 w-5 transition-transform group-hover:translate-x-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 8l4 4m0 0l-4 4m4-4H3" />
          </svg>
        </RouterLink>
      </div>
    </section>

    <!-- Trending Section -->
    <section class="container mx-auto px-6">
      <div class="mb-10 flex items-end justify-between">
        <div class="border-l-4 border-primary pl-4">
          <h2 class="text-3xl font-bold text-white font-display">Trending Now</h2>
          <p class="mt-2 text-gray-400">Most popular movies and shows this week</p>
        </div>
        <RouterLink :to="{ name: 'discover' }" class="text-sm font-bold text-white hover:text-primary transition-colors">
          View All &rarr;
        </RouterLink>
      </div>
      
      <div v-if="loading" class="grid grid-cols-2 gap-6 md:grid-cols-4 lg:grid-cols-5">
        <div v-for="n in 5" :key="n" class="aspect-[2/3] animate-pulse rounded-xl bg-white/10 border border-white/5"></div>
      </div>
      
      <div v-else class="grid grid-cols-2 gap-8 md:grid-cols-4 lg:grid-cols-5">
        <MoviePosterCard 
          v-for="movie in trendingMovies" 
          :key="movie.imdbID" 
          :movie="{
            title: movie.Title,
            year: movie.Year,
            poster: movie.Poster,
            rating: movie.Rating,
            imdbId: movie.imdbID
          }" 
        />
      </div>
    </section>
  </div>
</template>
