<script setup>
import { computed } from 'vue'
import { useAuthStore } from '../stores/auth'
import MoviePosterCard from '../components/shared/MoviePosterCard.vue'
import { removeWatch, removePinned } from '../services/profileService'

const auth = useAuthStore()

const watchlist = computed(() => auth.profile?.watchlist ?? [])
const pinned = computed(() => auth.profile?.pinned ?? [])

const handleRemoveWatch = async (imdbId) => {
  await removeWatch(imdbId)
  await auth.hydrate()
}

const handleRemovePinned = async (imdbId) => {
  await removePinned(imdbId)
  await auth.hydrate()
}
</script>

<template>
  <section class="space-y-12 pt-32">
    <div class="rounded-3xl border border-white/5 bg-surface/60 p-8 shadow-panel">
      <header class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-semibold text-white">Sabitlenen Filmler</h1>
          <p class="text-sm text-muted">Profiline yıldızlı eklediğin özel filmler.</p>
        </div>
        <span class="rounded-full border border-white/10 px-4 py-2 text-xs text-muted">{{ pinned.length }} film</span>
      </header>
      <div v-if="pinned.length === 0" class="mt-10 text-sm text-muted">
        Henüz sabitlenmiş film yok. Profiline vitrin eklemek için film detay sayfasından sabitle.
      </div>
      <div v-else class="mt-8 flex gap-6 overflow-x-auto pb-4">
        <div v-for="movie in pinned" :key="movie.imdbId" class="relative">
          <MoviePosterCard :highlight="true" :movie="{ title: movie.title, poster: movie.posterUrl, rating: '❤️', year: '', imdbId: movie.imdbId }" />
          <button
            class="absolute right-4 top-4 rounded-full bg-black/60 p-2 text-xs text-white hover:bg-danger/70"
            type="button"
            @click="handleRemovePinned(movie.imdbId)"
          >
            Kaldır
          </button>
        </div>
      </div>
    </div>

    <div class="rounded-3xl border border-white/5 bg-surface/60 p-8 shadow-panel">
      <header class="flex items-center justify-between">
        <div>
          <h2 class="text-xl font-semibold text-white">İzleme Listem</h2>
          <p class="text-sm text-muted">İzlediklerini takip et, notlarını düzenli tut.</p>
        </div>
        <span class="rounded-full border border-white/10 px-4 py-2 text-xs text-muted">{{ watchlist.length }} kayıt</span>
      </header>
      <div v-if="watchlist.length === 0" class="mt-10 text-sm text-muted">
        İzleme listen boş. Keşfet sayfasından film ekleyerek başlayabilirsin.
      </div>
      <div v-else class="mt-8 grid gap-6 md:grid-cols-2 xl:grid-cols-3">
        <article
          v-for="movie in watchlist"
          :key="movie.imdbId"
          class="flex gap-4 rounded-3xl border border-white/10 bg-background/60 p-5"
        >
          <img :alt="movie.title" :src="movie.posterUrl" class="h-32 w-24 rounded-2xl object-cover" />
          <div class="flex flex-1 flex-col gap-2">
            <div class="flex items-start justify-between">
              <div>
                <h3 class="text-lg font-semibold text-white">{{ movie.title }}</h3>
                <p class="text-xs text-muted">{{ movie.year }}</p>
              </div>
              <span class="rounded-full bg-primary/10 px-3 py-1 text-xs text-primary">{{ movie.rating }}/10</span>
            </div>
            <p class="flex-1 text-sm text-muted">{{ movie.note }}</p>
            <div class="flex items-center justify-between text-xs text-muted">
              <span>İzlendi: {{ new Date(movie.watchedAt).toLocaleDateString('tr-TR') }}</span>
              <button class="text-danger hover:underline" type="button" @click="handleRemoveWatch(movie.imdbId)">
                Kaldır
              </button>
            </div>
          </div>
        </article>
      </div>
    </div>
  </section>
</template>
