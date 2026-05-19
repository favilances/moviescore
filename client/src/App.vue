<script setup>
import { RouterView } from 'vue-router'
import { onMounted } from 'vue'
import MainNavigation from './components/navigation/MainNavigation.vue'
import SiteFooter from './components/navigation/SiteFooter.vue'
import { useAuthStore } from './stores/auth'

const auth = useAuthStore()

onMounted(() => {
  auth.hydrate()
})
</script>

<template>
  <div class="min-h-screen flex flex-col">
    <MainNavigation />
    <main class="flex-grow w-full">
      <RouterView />
    </main>
    <SiteFooter />
  </div>
</template>
