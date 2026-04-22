<template>
  <div class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)] pb-20 pt-6">
    <nav class="mb-6 text-sm font-montserrat text-coal/80" aria-label="Хлебные крошки">
      <ol class="flex flex-wrap items-center gap-2">
        <li><NuxtLink to="/" class="text-sand hover:text-olive">Главная</NuxtLink></li>
        <li aria-hidden="true" class="text-graphite">/</li>
        <li class="font-medium text-coal">Личный кабинет</li>
      </ol>
    </nav>

    <h1 class="mb-8 font-condensed text-3xl font-bold text-olive lg:text-[32px]">
      Личный кабинет
    </h1>

    <div class="flex flex-col gap-10 lg:flex-row lg:gap-12">
      <nav
        class="flex shrink-0 flex-wrap gap-2 lg:w-56 lg:flex-col lg:gap-1"
        aria-label="Разделы кабинета"
      >
        <NuxtLink
          to="/account"
          class="rounded-lg px-4 py-2.5 font-montserrat text-sm font-semibold transition lg:justify-start"
          :class="
            tab === 'info'
              ? 'bg-olive text-white shadow-sm'
              : 'bg-graphite/10 text-coal hover:bg-graphite/15'
          "
        >
          Информация
        </NuxtLink>
        <NuxtLink
          to="/account?tab=orders"
          class="rounded-lg px-4 py-2.5 font-montserrat text-sm font-semibold transition lg:justify-start"
          :class="
            tab === 'orders'
              ? 'bg-olive text-white shadow-sm'
              : 'bg-graphite/10 text-coal hover:bg-graphite/15'
          "
        >
          История заказов
        </NuxtLink>
      </nav>

      <div class="min-w-0 flex-1">
        <div v-if="loading" class="font-montserrat text-coal/70">
          Загрузка…
        </div>

        <!-- Информация -->
        <section v-else-if="tab === 'info'" aria-labelledby="acc-info-title">
          <h2 id="acc-info-title" class="mb-6 font-condensed text-xl font-bold text-olive">
            Данные аккаунта
          </h2>
          <form class="max-w-lg space-y-5" @submit.prevent="saveProfile">
            <div>
              <label class="mb-1 block font-montserrat text-sm font-medium text-coal">Email</label>
              <input
                :value="form.email"
                type="email"
                disabled
                class="w-full cursor-not-allowed rounded-lg border border-graphite/20 bg-graphite/10 px-4 py-2.5 font-montserrat text-sm text-coal/70"
              >
              <p class="mt-1 font-montserrat text-xs text-graphite">
                Email изменить нельзя. По нему восстанавливают доступ и приходят уведомления о заказах.
              </p>
            </div>
            <div class="grid gap-4 sm:grid-cols-2">
              <div>
                <label for="acc-fn" class="mb-1 block font-montserrat text-sm font-medium text-coal">Имя</label>
                <input
                  id="acc-fn"
                  v-model="form.first_name"
                  type="text"
                  autocomplete="given-name"
                  class="w-full rounded-lg border border-graphite/25 bg-white px-4 py-2.5 font-montserrat text-sm outline-none ring-sand/40 focus:ring-2"
                >
              </div>
              <div>
                <label for="acc-ln" class="mb-1 block font-montserrat text-sm font-medium text-coal">Фамилия</label>
                <input
                  id="acc-ln"
                  v-model="form.last_name"
                  type="text"
                  autocomplete="family-name"
                  class="w-full rounded-lg border border-graphite/25 bg-white px-4 py-2.5 font-montserrat text-sm outline-none ring-sand/40 focus:ring-2"
                >
              </div>
            </div>
            <div>
              <label for="acc-phone" class="mb-1 block font-montserrat text-sm font-medium text-coal">Телефон</label>
              <input
                id="acc-phone"
                v-model="form.phone"
                type="tel"
                autocomplete="tel"
                class="w-full rounded-lg border border-graphite/25 bg-white px-4 py-2.5 font-montserrat text-sm outline-none ring-sand/40 focus:ring-2"
              >
            </div>
            <div class="rounded-lg border border-graphite/10 bg-cream/60 px-4 py-3 font-montserrat text-xs text-graphite">
              Роль: <span class="font-semibold text-coal">{{ roleLabel }}</span>
              · Регистрация: {{ form.created_at ? formatDateRu(form.created_at) : '—' }}
            </div>
            <p v-if="profileMsg" class="font-montserrat text-sm text-olive">
              {{ profileMsg }}
            </p>
            <p v-if="profileErr" class="font-montserrat text-sm text-red-600">
              {{ profileErr }}
            </p>
            <button
              type="submit"
              class="rounded-md bg-sand px-6 py-2.5 font-montserrat text-sm font-bold text-white shadow-sm transition hover:brightness-95 disabled:opacity-60"
              :disabled="savingProfile"
            >
              {{ savingProfile ? 'Сохранение…' : 'Сохранить изменения' }}
            </button>
          </form>
        </section>

        <!-- Заказы -->
        <section v-else aria-labelledby="acc-orders-title">
          <h2 id="acc-orders-title" class="mb-6 font-condensed text-xl font-bold text-olive">
            История заказов
          </h2>
          <p v-if="!orders.length" class="rounded-xl border border-dashed border-graphite/25 bg-cream/60 p-8 font-montserrat text-coal/70">
            Заказов пока нет. Перейдите в
            <NuxtLink to="/catalog" class="font-semibold text-sand hover:text-olive">каталог</NuxtLink>.
          </p>
          <ul v-else class="space-y-4">
            <li v-for="o in orders" :key="o.id">
              <button
                type="button"
                class="w-full rounded-xl border border-graphite/15 bg-white/90 p-5 text-left shadow-sm transition hover:border-sand/40 hover:shadow-md"
                @click="openOrderModal(o)"
              >
                <div class="flex flex-wrap items-start justify-between gap-3">
                  <div>
                    <p class="font-condensed text-lg font-semibold text-coal">
                      Заказ № {{ o.id }}
                    </p>
                    <p class="mt-1 font-montserrat text-sm text-graphite">
                      {{ formatDateRu(o.created_at) }}
                    </p>
                  </div>
                  <div class="text-right">
                    <p class="font-condensed text-lg font-bold text-sand">
                      {{ formatPriceRub(o.total_price) }}
                    </p>
                    <p class="mt-1 inline-block rounded-full bg-graphite/10 px-3 py-0.5 font-montserrat text-xs font-medium text-coal">
                      {{ statusLabel(o.status) }}
                    </p>
                  </div>
                </div>
                <p class="mt-3 font-montserrat text-xs text-sand underline-offset-2">
                  Нажмите для подробностей
                </p>
              </button>
            </li>
          </ul>
        </section>
      </div>
    </div>

    <Teleport to="body">
      <Transition name="fade">
        <div
          v-if="modalOpen"
          class="fixed inset-0 z-[2000] flex items-center justify-center bg-coal/50 p-4"
          role="dialog"
          aria-modal="true"
          aria-labelledby="order-detail-title"
          @click.self="closeModal"
        >
          <div class="relative max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl border border-graphite/15 bg-cream p-6 shadow-2xl lg:p-8">
            <button
              type="button"
              class="absolute right-3 top-3 flex h-10 w-10 items-center justify-center rounded-full text-graphite transition hover:bg-white hover:text-coal"
              aria-label="Закрыть"
              @click="closeModal"
            >
              ×
            </button>

            <div v-if="detailPending" class="py-12 text-center font-montserrat text-coal/70">
              Загрузка…
            </div>

            <p v-else-if="detailError" class="py-8 font-montserrat text-sm text-red-600">
              {{ detailError }}
            </p>

            <template v-else-if="detail">
              <h2 id="order-detail-title" class="pr-10 font-condensed text-2xl font-bold text-olive">
                Заказ № {{ detail.order.id }}
              </h2>
              <dl class="mt-6 space-y-3 font-montserrat text-sm">
                <div class="flex justify-between gap-4 border-b border-graphite/10 pb-2">
                  <dt class="text-graphite">Статус</dt>
                  <dd class="font-semibold text-coal">{{ statusLabel(detail.order.status) }}</dd>
                </div>
                <div class="flex justify-between gap-4 border-b border-graphite/10 pb-2">
                  <dt class="text-graphite">Дата</dt>
                  <dd>{{ formatDateRu(detail.order.created_at) }}</dd>
                </div>
                <div class="flex justify-between gap-4 border-b border-graphite/10 pb-2">
                  <dt class="text-graphite">Сумма</dt>
                  <dd class="font-condensed font-bold text-sand">{{ formatPriceRub(detail.order.total_price) }}</dd>
                </div>
                <div class="flex justify-between gap-4 border-b border-graphite/10 pb-2">
                  <dt class="text-graphite">Email</dt>
                  <dd class="break-all">{{ detail.order.email }}</dd>
                </div>
                <div class="flex justify-between gap-4 border-b border-graphite/10 pb-2">
                  <dt class="text-graphite">Телефон</dt>
                  <dd>{{ detail.order.phone }}</dd>
                </div>
                <div class="border-b border-graphite/10 pb-2">
                  <dt class="text-graphite">Адрес доставки</dt>
                  <dd class="mt-1 whitespace-pre-wrap">{{ detail.order.address }}</dd>
                </div>
                <div v-if="detail.order.comment?.trim()" class="border-b border-graphite/10 pb-2">
                  <dt class="text-graphite">Комментарий</dt>
                  <dd class="mt-1 whitespace-pre-wrap">{{ detail.order.comment }}</dd>
                </div>
              </dl>

              <h3 class="mt-8 font-condensed text-lg font-bold text-olive">
                Состав заказа
              </h3>
              <div class="mt-4 overflow-hidden rounded-xl border border-graphite/10">
                <table class="w-full border-collapse font-montserrat text-sm">
                  <thead>
                    <tr class="bg-graphite/10 text-left text-xs uppercase tracking-wide text-graphite">
                      <th class="px-3 py-2">Товар</th>
                      <th class="px-3 py-2 text-center">Кол-во</th>
                      <th class="px-3 py-2 text-right">Сумма</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="line in detail.items"
                      :key="line.id"
                      class="border-t border-graphite/10 bg-white/80"
                    >
                      <td class="px-3 py-2.5">
                        {{ line.title }}
                      </td>
                      <td class="px-3 py-2.5 text-center">{{ line.quantity }}</td>
                      <td class="px-3 py-2.5 text-right font-semibold">
                        {{ formatPriceRub(line.total_price) }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </template>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import type { CustomerOrder, CustomerOrderLine, UserProfile } from '~/types/api'
import { formatDateRu, formatPriceRub } from '~/utils/format'

definePageMeta({
  middleware: 'auth',
})

const route = useRoute()
const axios = useNuxtApp().$axios

const tab = computed(() => (route.query.tab === 'orders' ? 'orders' : 'info'))

const loading = ref(true)
const orders = ref<CustomerOrder[]>([])

const form = reactive({
  email: '',
  first_name: '',
  last_name: '',
  phone: '',
  role: '',
  created_at: '',
})

const savingProfile = ref(false)
const profileMsg = ref('')
const profileErr = ref('')

const modalOpen = ref(false)
const detailPending = ref(false)
const detailError = ref('')
const detail = ref<{ order: CustomerOrder; items: CustomerOrderLine[] } | null>(null)

const roleLabel = computed(() => {
  const r = form.role
  if (r === 'admin') return 'Администратор'
  return 'Покупатель'
})

function statusLabel(status: string): string {
  const map: Record<string, string> = {
    new: 'Новый',
    in_progress: 'В работе',
    paid: 'Оплачен',
    delivered: 'Доставлен',
    cancelled: 'Отменён',
  }
  return map[status] ?? status
}

async function loadData() {
  if (!axios) return
  loading.value = true
  profileMsg.value = ''
  profileErr.value = ''
  try {
    const [prof, ord] = await Promise.all([
      axios.get<UserProfile>('/profile'),
      axios.get<CustomerOrder[]>('/orders'),
    ])
    const u = prof.data
    form.email = u.email
    form.first_name = u.first_name ?? ''
    form.last_name = u.last_name ?? ''
    form.phone = u.phone ?? ''
    form.role = u.role
    form.created_at = u.created_at ?? ''
    orders.value = ord.data
  } catch {
    profileErr.value = 'Не удалось загрузить данные.'
  } finally {
    loading.value = false
  }
}

onMounted(() => loadData())

async function saveProfile() {
  if (!axios) return
  savingProfile.value = true
  profileMsg.value = ''
  profileErr.value = ''
  try {
    await axios.put('/profile', {
      first_name: form.first_name.trim(),
      last_name: form.last_name.trim(),
      phone: form.phone.trim(),
    })
    profileMsg.value = 'Изменения сохранены.'
    await loadData()
  } catch {
    profileErr.value = 'Не удалось сохранить. Попробуйте позже.'
  } finally {
    savingProfile.value = false
  }
}

async function openOrderModal(o: CustomerOrder) {
  if (!axios) return
  modalOpen.value = true
  detail.value = null
  detailError.value = ''
  detailPending.value = true
  try {
    const { data } = await axios.get<{ order: CustomerOrder; items: CustomerOrderLine[] }>(
      `/orders/${o.id}`,
    )
    detail.value = data
  } catch {
    detail.value = null
    detailError.value = 'Не удалось загрузить заказ.'
  } finally {
    detailPending.value = false
  }
}

function closeModal() {
  modalOpen.value = false
  detail.value = null
  detailError.value = ''
}

useSeoMeta({
  title: 'Личный кабинет',
  description: 'Профиль и история заказов.',
})
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
