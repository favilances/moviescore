<script setup>
const props = defineProps({
  movie: {
    type: Object,
    required: true,
  },
  highlight: {
    type: Boolean,
    default: false,
  },
})
</script>

<template>
  <div v-if="!movie.imdbId" class="hidden"></div>
  <RouterLink
    v-else
    :to="{ name: 'movie', params: { imdbId: movie.imdbId } }"
    class="group relative flex w-40 shrink-0 flex-col overflow-hidden rounded-3xl border border-white/5 bg-surface/90 shadow-panel transition hover:-translate-y-1 hover:shadow-primary/30"
    :class="{ 'ring-2 ring-primary/60': highlight }"
  >
    <div class="relative h-56 w-full overflow-hidden">
      <img :alt="movie.title" :src="movie.poster" class="h-full w-full object-cover transition group-hover:scale-105" />
      <div class="absolute inset-x-0 bottom-0 h-24 bg-gradient-to-t from-black/90 via-black/10"></div>
      <span class="absolute left-4 top-4 inline-flex items-center gap-1 rounded-full bg-black/50 px-3 py-1 text-xs font-semibold text-amber-300">
        <svg class="h-3 w-3" fill="currentColor" viewBox="0 0 20 20">
          <path d="M10 15.27 16.18 18l-1.64-7.03L20 7.24l-7.19-.61L10 0 7.19 6.63 0 7.24l5.46 3.73L3.82 18z" />
        </svg>
        {{ movie.rating }}
      </span>
    </div>
    <div class="flex flex-1 flex-col gap-1 p-4">
      <p class="text-sm font-semibold text-white line-clamp-2">{{ movie.title }}</p>
      <p class="text-xs uppercase tracking-wider text-muted">{{ movie.year }}</p>
    </div>
  </RouterLink>
</template>
