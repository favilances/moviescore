<template>
  <footer class="border-t border-white/5 bg-background/90 py-10">
    <div class="mx-auto flex w-full max-w-7xl flex-col gap-6 px-6 text-sm text-muted md:flex-row md:items-center md:justify-between">
      <div>
        <p class="text-white">© 2025 Moviescore. Tüm hakları saklıdır.</p>
        <div class="mt-2 flex items-center gap-4">
          <RouterLink class="hover:text-white" to="/about">Hakkımızda</RouterLink>
          <RouterLink class="hover:text-white" to="/contact">İletişim</RouterLink>
          <RouterLink class="hover:text-white" to="/terms">Kullanım Koşulları</RouterLink>
        </div>
      </div>
      <div class="flex items-center gap-3">
        <button class="rounded-full border border-white/10 px-4 py-2 text-muted hover:text-white" type="button">TR</button>
        <div class="flex gap-3">
          <a aria-label="Instagram" class="rounded-full border border-white/10 p-2 text-muted hover:text-white" href="#">
            <svg class="h-4 w-4" fill="currentColor" viewBox="0 0 24 24">
              <path d="M7 2h10a5 5 0 0 1 5 5v10a5 5 0 0 1-5 5H7a5 5 0 0 1-5-5V7a5 5 0 0 1 5-5Zm0 2a3 3 0 0 0-3 3v10a3 3 0 0 0 3 3h10a3 3 0 0 0 3-3V7a3 3 0 0 0-3-3H7Zm5 4.5A4.5 4.5 0 1 1 7.5 13 4.5 4.5 0 0 1 12 8.5Zm0 2A2.5 2.5 0 1 0 14.5 13 2.5 2.5 0 0 0 12 10.5Zm4.75-4.5a1.25 1.25 0 1 1-1.25 1.25 1.25 1.25 0 0 1 1.25-1.25Z" />
            </svg>
          </a>
          <a aria-label="Twitter" class="rounded-full border border-white/10 p-2 text-muted hover:text-white" href="#">
            <svg class="h-4 w-4" fill="currentColor" viewBox="0 0 24 24">
              <path d="M20.94 2 13.86 9.77 6.1 2H2l9.44 10.05L2.4 22h3.16l7.15-7.61 7.11 7.61H22l-9.44-10.05L21.6 2z" />
            </svg>
          </a>
        </div>
      </div>
    </div>
  </footer>
</template>
