<script setup>
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { fetchContacts, fetchConversation, sendMessage } from '../services/messageService'

const route = useRoute()
const router = useRouter()

const contacts = ref([])
const selectedContact = ref(null)
const messages = ref([])
const messageText = ref('')
const loading = ref(true)

const loadContacts = async () => {
  loading.value = true
  try {
    const { data } = await fetchContacts()
    contacts.value = data.data
    if (route.query.with) {
      selectContact(route.query.with)
    }
  } finally {
    loading.value = false
  }
}

const selectContact = async (id) => {
  const contact = contacts.value.find((item) => item.id === id)
  if (!contact) return
  selectedContact.value = contact
  const { data } = await fetchConversation(id)
  messages.value = data.data
  router.replace({ query: { with: id } })
}

const handleSend = async () => {
  if (!selectedContact.value || !messageText.value.trim()) return
  await sendMessage({ receiverId: selectedContact.value.id, content: messageText.value.trim() })
  messageText.value = ''
  await selectContact(selectedContact.value.id)
}

onMounted(loadContacts)

watch(
  () => route.query.with,
  (val) => {
    if (val && (!selectedContact.value || selectedContact.value.id !== val)) {
      selectContact(val)
    }
  }
)
</script>

<template>
  <section class="rounded-3xl border border-white/5 bg-surface/60 shadow-panel">
    <div class="grid min-h-[520px] grid-cols-1 lg:grid-cols-[320px_1fr]">
      <aside class="border-b border-white/5 lg:border-b-0 lg:border-r">
        <header class="flex items-center justify-between px-6 py-5">
          <h1 class="text-lg font-semibold text-white">Mesajlar</h1>
          <button class="rounded-full border border-white/10 px-3 py-1 text-xs text-muted hover:text-white" type="button">
            Yeni
          </button>
        </header>
        <div class="h-[400px] overflow-y-auto px-3 pb-6">
          <div v-if="loading" class="space-y-3">
            <div v-for="n in 6" :key="n" class="h-16 animate-pulse rounded-2xl bg-background/60"></div>
          </div>
          <div v-else-if="contacts.length === 0" class="px-3 text-sm text-muted">
            Henüz mesaj yok.
          </div>
          <ul v-else class="space-y-2">
            <li
              v-for="contact in contacts"
              :key="contact.id"
              :class="[
                'cursor-pointer rounded-2xl border border-transparent px-4 py-3 text-sm transition',
                selectedContact?.id === contact.id ? 'border-primary/50 bg-primary/10 text-white' : 'hover:bg-background/60 text-muted',
              ]"
              @click="selectContact(contact.id)"
            >
              <p class="font-semibold text-white">{{ contact.displayName }}</p>
              <p class="text-xs text-muted">{{ contact.watchlist?.length ?? 0 }} izlenen</p>
            </li>
          </ul>
        </div>
      </aside>

      <div class="flex flex-col">
        <header class="flex items-center justify-between border-b border-white/5 px-6 py-5">
          <div v-if="selectedContact" class="flex items-center gap-3">
            <div class="flex h-10 w-10 items-center justify-center rounded-full bg-primary/20 text-sm font-semibold text-primary">
              {{ selectedContact.displayName.slice(0, 1) }}
            </div>
            <div>
              <p class="text-sm font-semibold text-white">{{ selectedContact.displayName }}</p>
              <p class="text-xs text-muted">{{ selectedContact.bio || 'Sohbete hazır.' }}</p>
            </div>
          </div>
          <div v-else class="text-sm text-muted">Kişi seçiniz.</div>
        </header>

        <div class="flex-1 space-y-4 overflow-y-auto px-6 py-6">
          <div v-if="!selectedContact" class="text-sm text-muted">Bir kişiyi seçerek mesajlaşmaya başlayın.</div>
          <div v-else-if="messages.length === 0" class="text-sm text-muted">Henüz mesaj yok.</div>
          <div v-else class="space-y-3">
            <div
              v-for="message in messages"
              :key="message.id"
              :class="[
                'max-w-md rounded-3xl px-5 py-3 text-sm',
                message.senderId === selectedContact.id
                  ? 'bg-background/70 text-muted'
                  : 'ml-auto bg-primary text-white',
              ]"
            >
              {{ message.content }}
              <span class="mt-2 block text-right text-[10px] text-white/60">
                {{ new Date(message.createdAt).toLocaleTimeString('tr-TR', { hour: '2-digit', minute: '2-digit' }) }}
              </span>
            </div>
          </div>
        </div>

        <footer v-if="selectedContact" class="border-t border-white/5 px-6 py-5">
          <form class="flex items-center gap-3" @submit.prevent="handleSend">
            <input
              v-model="messageText"
              class="flex-1 rounded-full border border-white/10 bg-background/80 px-5 py-3 text-sm text-white focus:border-primary focus:outline-none"
              placeholder="Mesajını yaz..."
            />
            <button class="rounded-full bg-primary px-5 py-3 text-sm font-semibold text-white" type="submit">
              Gönder
            </button>
          </form>
        </footer>
      </div>
    </div>
  </section>
</template>
