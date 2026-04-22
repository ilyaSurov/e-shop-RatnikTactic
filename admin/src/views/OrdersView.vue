<script setup lang="ts">
import { onMounted, ref } from 'vue'
import AdminLayout from '../components/AdminLayout.vue'
import { api } from '../api'
import type { AdminOrderDetail, Order } from '../types/api'

const orders = ref<Order[]>([])
const orderStatuses = ['new', 'in_progress', 'paid', 'delivered', 'cancelled']

const detailOpen = ref(false)
const detailLoading = ref(false)
const detailError = ref('')
const detailData = ref<AdminOrderDetail | null>(null)

async function loadOrders() {
  const { data } = await api.getOrders()
  orders.value = data
}

async function updateStatus(id: number, status: string, ev: Event) {
  ev.stopPropagation()
  await api.setOrderStatus(id, status)
  await loadOrders()
  if (detailData.value?.order.id === id) {
    const { data } = await api.getOrder(id)
    detailData.value = data
  }
}

async function openDetail(order: Order) {
  detailOpen.value = true
  detailLoading.value = true
  detailError.value = ''
  detailData.value = null
  try {
    const { data } = await api.getOrder(order.id)
    detailData.value = data
  } catch {
    detailError.value = 'Не удалось загрузить заказ.'
  } finally {
    detailLoading.value = false
  }
}

function closeDetail() {
  detailOpen.value = false
  detailData.value = null
  detailError.value = ''
}

function fmtDate(iso: string) {
  try {
    return new Date(iso).toLocaleString('ru-RU')
  } catch {
    return iso
  }
}

onMounted(loadOrders)
</script>

<template>
  <AdminLayout>
    <section class="rounded-lg bg-white p-4 shadow">
      <h3 class="mb-2 text-lg font-semibold">
        Заказы
      </h3>
      <p class="mb-4 text-sm text-gray-600">
        Нажмите на заказ, чтобы открыть состав и контактные данные.
      </p>
      <div class="space-y-3">
        <article
          v-for="item in orders"
          :key="item.id"
          class="cursor-pointer rounded border p-3 transition hover:border-gray-400 hover:bg-gray-50"
          role="button"
          tabindex="0"
          @click="openDetail(item)"
          @keydown.enter.prevent="openDetail(item)"
        >
          <p class="font-medium">
            Заказ #{{ item.id }}
          </p>
          <p class="text-sm text-gray-700">
            Сумма: {{ item.total_price }} | {{ item.address }}
          </p>
          <div class="mt-2 flex items-center gap-2" @click.stop>
            <span class="text-sm text-gray-600">Статус:</span>
            <select
              :value="item.status"
              class="rounded border px-2 py-1"
              @change="updateStatus(item.id, ($event.target as HTMLSelectElement).value, $event)"
            >
              <option v-for="status in orderStatuses" :key="status" :value="status">
                {{ status }}
              </option>
            </select>
          </div>
        </article>
      </div>
    </section>

    <Teleport to="body">
      <div
        v-if="detailOpen"
        class="fixed inset-0 z-[100] flex items-end justify-center bg-black/40 p-4 sm:items-center"
        role="dialog"
        aria-modal="true"
        aria-labelledby="order-detail-title"
        @click.self="closeDetail"
      >
        <div
          class="max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-lg bg-white p-5 shadow-xl"
          @click.stop
        >
          <div class="mb-4 flex items-start justify-between gap-4">
            <h4 id="order-detail-title" class="text-lg font-semibold">
              Детали заказа
            </h4>
            <button
              type="button"
              class="rounded px-2 py-1 text-sm text-gray-600 hover:bg-gray-100"
              @click="closeDetail"
            >
              Закрыть
            </button>
          </div>

          <div v-if="detailLoading" class="py-8 text-center text-gray-600">
            Загрузка…
          </div>
          <p v-else-if="detailError" class="text-red-600">
            {{ detailError }}
          </p>
          <template v-else-if="detailData">
            <div class="space-y-3 border-b pb-4 text-sm">
              <p><span class="text-gray-600">Номер:</span> #{{ detailData.order.id }}</p>
              <p><span class="text-gray-600">Пользователь (ID):</span> {{ detailData.order.user_id }}</p>
              <p><span class="text-gray-600">Статус:</span> {{ detailData.order.status }}</p>
              <p><span class="text-gray-600">Сумма:</span> {{ detailData.order.total_price }}</p>
              <p><span class="text-gray-600">Адрес:</span> {{ detailData.order.address }}</p>
              <p v-if="detailData.order.comment">
                <span class="text-gray-600">Комментарий:</span> {{ detailData.order.comment }}
              </p>
              <p><span class="text-gray-600">Телефон:</span> {{ detailData.order.phone }}</p>
              <p><span class="text-gray-600">Email:</span> {{ detailData.order.email }}</p>
              <p><span class="text-gray-600">Создан:</span> {{ fmtDate(detailData.order.created_at) }}</p>
              <p><span class="text-gray-600">Обновлён:</span> {{ fmtDate(detailData.order.updated_at) }}</p>
            </div>

            <h5 class="mt-4 font-medium">
              Позиции
            </h5>
            <div class="mt-2 overflow-x-auto">
              <table class="min-w-full border-collapse text-sm">
                <thead>
                  <tr class="border-b bg-gray-50 text-left">
                    <th class="px-2 py-2 font-medium">
                      Товар
                    </th>
                    <th class="px-2 py-2 font-medium">
                      Кол-во
                    </th>
                    <th class="px-2 py-2 font-medium">
                      Цена
                    </th>
                    <th class="px-2 py-2 font-medium">
                      Сумма
                    </th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="line in detailData.items" :key="line.id" class="border-b border-gray-100">
                    <td class="px-2 py-2">
                      {{ line.title }}
                      <span class="block text-xs text-gray-500">product_id: {{ line.product_id }}</span>
                    </td>
                    <td class="px-2 py-2">
                      {{ line.quantity }}
                    </td>
                    <td class="px-2 py-2">
                      {{ line.price }}
                    </td>
                    <td class="px-2 py-2">
                      {{ line.total_price }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </template>
        </div>
      </div>
    </Teleport>
  </AdminLayout>
</template>
