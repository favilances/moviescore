<template>
  <section class="mx-auto flex max-w-lg flex-col items-center gap-6 rounded-3xl border border-white/5 bg-surface/60 p-12 text-center shadow-panel">
    <div class="flex h-16 w-16 items-center justify-center rounded-full bg-primary/20 text-2xl font-semibold text-primary">404</div>
    <h1 class="text-2xl font-semibold text-white">Aradığın sayfa bulunamadı</h1>
    <p class="text-sm text-muted">
      Bağlantı hatalı olabilir veya içerik kaldırılmış olabilir. Ana sayfaya dönerek keşfetmeye devam et.
    </p>
    <RouterLink class="rounded-full bg-primary px-6 py-3 text-sm font-semibold text-white" :to="{ name: 'home' }">
      Ana Sayfaya Dön
    </RouterLink>
  </section>
</template>
