<script setup>
import { onMounted, ref, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { fetchMetadata, listComments, addComment } from '../services/movieService'
import { upsertWatch, addPinned } from '../services/profileService'
import { useAuthStore } from '../stores/auth'
import MoviePosterCard from '../components/shared/MoviePosterCard.vue'

const props = defineProps({
  imdbId: {
    type: String,
    required: true,
  },
})

const route = useRoute()
const auth = useAuthStore()

const isLoading = ref(true)
const metadata = ref(null)
const comments = ref([])
const error = ref('')
const commentForm = ref({ rating: 8, content: '' })
const submitting = ref(false)

const actors = computed(() => metadata.value?.Cast || [])
const similarMovies = computed(() => metadata.value?.Similar || [])
const genres = computed(() => metadata.value?.Genre ? metadata.value.Genre.split(',').map((item) => item.trim()) : [])

const loadData = async (id) => {
  try {
    isLoading.value = true
    const [{ data: meta }, { data: commentData }] = await Promise.all([
      fetchMetadata(id),
      listComments(id),
    ])
    metadata.value = meta.data
    comments.value = commentData.data
  } catch (err) {
    error.value = err.response?.data?.error ?? 'Film bilgileri alınamadı'
  } finally {
    isLoading.value = false
  }
}

onMounted(() => loadData(props.imdbId))

watch(
  () => route.params.imdbId,
  (val) => {
    if (typeof val === 'string') {
      loadData(val)
    }
  }
)

const submitComment = async () => {
  if (!auth.isAuthenticated) {
    alert('Yorum yapmak için lütfen giriş yapın.')
    return
  }
  submitting.value = true
  try {
    await addComment(props.imdbId, {
      imdbId: props.imdbId,
      rating: commentForm.value.rating,
      content: commentForm.value.content,
    })
    commentForm.value.content = ''
    await loadData(props.imdbId)
  } catch (err) {
    error.value = err.response?.data?.error ?? 'Yorum kaydedilemedi'
  } finally {
    submitting.value = false
  }
}

const openTrailer = () => {
  if (metadata.value?.Trailer) {
    window.open(metadata.value.Trailer, '_blank')
  }
}

const toggleWatchlist = async () => {
  if (!auth.isAuthenticated) {
    alert('İzleme listesine eklemek için lütfen giriş yapın.')
    return
  }
  try {
    await upsertWatch({
      imdbId: props.imdbId,
      title: metadata.value.Title,
      year: metadata.value.Year,
      posterUrl: metadata.value.Poster,
      rating: Number(metadata.value.imdbRating) || 0,
      note: '',
      watchedAt: new Date().toISOString(),
    })
    alert('İzleme listesine eklendi!')
  } catch (err) {
    alert('Bir hata oluştu.')
  }
}

const togglePinned = async () => {
  if (!auth.isAuthenticated) {
    alert('Sabitlemek için lütfen giriş yapın.')
    return
  }
  try {
    await addPinned({
      imdbId: props.imdbId,
      title: metadata.value.Title,
      posterUrl: metadata.value.Poster,
    })
    alert('Profile sabitlendi!')
  } catch (err) {
    alert('Bir hata oluştu.')
  }
}
</script>

<template>
  <div v-if="isLoading" class="flex h-screen items-center justify-center">
    <div class="h-12 w-12 animate-spin rounded-full border-4 border-primary border-t-transparent"></div>
  </div>

  <div v-else-if="metadata" class="relative min-h-screen">
    <!-- Hero Backdrop -->
    <div class="absolute inset-0 h-[80vh] w-full overflow-hidden">
      <div class="absolute inset-0 bg-gradient-to-b from-transparent via-background/60 to-background z-10"></div>
      <div class="absolute inset-0 bg-gradient-to-r from-background via-background/40 to-transparent z-10"></div>
      <img 
        :src="metadata.Backdrop || metadata.Poster" 
        class="h-full w-full object-cover opacity-60 blur-sm scale-105" 
        alt="Backdrop"
      />
    </div>

    <div class="relative z-20 container mx-auto px-6 pt-32 pb-20">
      <div class="flex flex-col lg:flex-row gap-12 items-start">
        <!-- Poster -->
        <div class="shrink-0 w-72 lg:w-80 rounded-2xl overflow-hidden shadow-2xl shadow-black/50 ring-1 ring-white/10">
          <img :src="metadata.Poster" :alt="metadata.Title" class="w-full h-auto object-cover" />
        </div>

        <!-- Info -->
        <div class="flex-1 space-y-6 pt-4">
          <div>
            <div class="flex items-center gap-3 mb-4">
              <span class="px-3 py-1 rounded bg-amber-500/20 text-amber-400 text-sm font-bold flex items-center gap-1">
                <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20"><path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"/></svg>
                {{ metadata.imdbRating }}
              </span>
              <span v-if="metadata.imdbRating >= 8.5" class="px-3 py-1 rounded bg-primary/20 text-primary text-sm font-bold uppercase tracking-wider">Masterpiece</span>
            </div>
            
            <h1 class="text-5xl lg:text-6xl font-black text-white leading-tight font-display mb-2">{{ metadata.Title }}</h1>
            
            <div class="flex flex-wrap items-center gap-4 text-sm text-gray-300 font-medium">
              <span class="uppercase border border-white/20 px-2 py-0.5 rounded text-xs">{{ metadata.Rated }}</span>
              <span>{{ metadata.Year }}</span>
              <span class="w-1 h-1 rounded-full bg-gray-500"></span>
              <span>{{ metadata.Genre }}</span>
              <span class="w-1 h-1 rounded-full bg-gray-500"></span>
              <span>{{ metadata.Runtime }}</span>
            </div>
          </div>

          <div class="flex items-center gap-4 py-4">
            <button @click="openTrailer" class="flex items-center gap-2 bg-white text-black px-6 py-3 rounded-full font-bold hover:bg-gray-200 transition">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
              Watch Trailer
            </button>
            <button @click="togglePinned" class="p-3 rounded-full border border-white/20 hover:bg-white/10 transition text-white">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4.318 6.318a4.5 4.5 0 000 6.364L12 20.364l7.682-7.682a4.5 4.5 0 00-6.364-6.364L12 7.636l-1.318-1.318a4.5 4.5 0 00-6.364 0z"/></svg>
            </button>
            <button @click="toggleWatchlist" class="p-3 rounded-full border border-white/20 hover:bg-white/10 transition text-white">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 5a2 2 0 012-2h10a2 2 0 012 2v16l-7-3.5L5 21V5z"/></svg>
            </button>
          </div>

          <div class="max-w-3xl">
            <h3 class="text-lg font-bold text-white mb-2">Summary</h3>
            <p class="text-gray-300 leading-relaxed text-lg">{{ metadata.Plot }}</p>
          </div>

          <div class="grid grid-cols-2 md:grid-cols-3 gap-8 pt-4 border-t border-white/10">
            <div>
              <span class="block text-sm text-gray-400 mb-1">Director</span>
              <span class="text-white font-medium">{{ metadata.Director }}</span>
            </div>
            <div>
              <span class="block text-sm text-gray-400 mb-1">Writers</span>
              <span class="text-white font-medium">{{ metadata.Writer }}</span>
            </div>
            <div>
              <span class="block text-sm text-gray-400 mb-1">Status</span>
              <span class="text-white font-medium">Released</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Cast Section -->
      <div class="mt-20">
        <div class="flex items-center gap-3 mb-8 border-l-4 border-primary pl-4">
          <h2 class="text-2xl font-bold text-white">Top Billed Cast</h2>
        </div>
        <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4">
          <div v-for="actor in actors" :key="actor.name" class="bg-surface rounded-xl overflow-hidden border border-white/5 hover:border-primary/30 transition group">
            <div class="aspect-[2/3] overflow-hidden bg-black/50">
              <img v-if="actor.image" :src="actor.image" :alt="actor.name" class="w-full h-full object-cover group-hover:scale-105 transition duration-500" />
              <div v-else class="w-full h-full flex items-center justify-center text-gray-600">
                <svg class="w-12 h-12" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"/></svg>
              </div>
            </div>
            <div class="p-3">
              <p class="font-bold text-white text-sm truncate">{{ actor.name }}</p>
              <p class="text-xs text-gray-400 truncate">{{ actor.character }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Similar Movies -->
      <div class="mt-20" v-if="similarMovies.length > 0">
        <div class="flex items-center gap-3 mb-8 border-l-4 border-secondary pl-4">
          <h2 class="text-2xl font-bold text-white">Similar Movies</h2>
        </div>
        <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-6">
          <MoviePosterCard 
            v-for="movie in similarMovies" 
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
      </div>

      <!-- Reviews Section -->
      <div class="mt-20 grid lg:grid-cols-[2fr,1fr] gap-12">
        <div>
          <div class="flex items-center gap-3 mb-8 border-l-4 border-amber-500 pl-4">
            <h2 class="text-2xl font-bold text-white">Reviews</h2>
          </div>
          
          <div class="bg-surface/50 rounded-2xl p-6 border border-white/5 mb-8">
            <form @submit.prevent="submitComment" class="flex gap-4">
              <div class="h-10 w-10 rounded-full bg-primary/20 flex items-center justify-center text-primary font-bold shrink-0">
                {{ auth.initials || '?' }}
              </div>
              <div class="flex-1">
                <div class="flex items-center gap-4 mb-3">
                  <span class="text-sm text-gray-400">Rating:</span>
                  <input 
                    v-model.number="commentForm.rating" 
                    type="number" max="10" min="0" step="0.1" 
                    class="bg-black/30 border border-white/10 rounded px-2 py-1 text-white w-20 text-center focus:border-primary focus:outline-none"
                  />
                  <span class="text-amber-400 text-sm">/ 10</span>
                </div>
                <textarea 
                  v-model="commentForm.content"
                  placeholder="Write a review..." 
                  class="w-full bg-black/30 border border-white/10 rounded-xl p-4 text-white placeholder-gray-500 focus:border-primary focus:outline-none min-h-[100px]"
                ></textarea>
                <div class="flex justify-end mt-3">
                  <button 
                    type="submit" 
                    :disabled="!auth.isAuthenticated || submitting"
                    class="bg-white text-black px-6 py-2 rounded-full font-bold text-sm hover:bg-gray-200 transition disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    Post Review
                  </button>
                </div>
              </div>
            </form>
          </div>

          <div class="space-y-6">
            <div v-for="comment in comments" :key="comment.id" class="bg-surface rounded-2xl p-6 border border-white/5">
              <div class="flex items-start justify-between mb-4">
                <div class="flex items-center gap-3">
                  <div class="h-10 w-10 rounded-full bg-gradient-to-br from-gray-700 to-gray-900 flex items-center justify-center text-white font-bold">
                    {{ comment.userName?.slice(0, 1) }}
                  </div>
                  <div>
                    <h4 class="font-bold text-white">{{ comment.userName }}</h4>
                    <p class="text-xs text-gray-500">{{ new Date(comment.createdAt).toLocaleDateString() }}</p>
                  </div>
                </div>
                <div class="flex items-center gap-1 bg-black/30 px-2 py-1 rounded-lg border border-white/5">
                  <svg class="w-3 h-3 text-amber-400" fill="currentColor" viewBox="0 0 20 20"><path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"/></svg>
                  <span class="text-sm font-bold text-white">{{ comment.rating }}</span>
                </div>
              </div>
              <p class="text-gray-300 leading-relaxed">{{ comment.content }}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>

  <div v-else class="flex h-screen items-center justify-center text-red-500">
    {{ error }}
  </div>
</template>
