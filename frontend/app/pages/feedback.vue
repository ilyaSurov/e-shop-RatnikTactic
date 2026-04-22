<template>
  <div class="mx-auto max-w-xl px-[clamp(2.5rem,6vw,5rem)] pb-28 pt-8">
    <h1 class="mb-2 font-condensed text-3xl font-bold text-olive lg:text-[40px]">
      Обратная связь
    </h1>
    <p class="mb-10 font-montserrat text-coal/80">
      Оставьте сообщение — ответим на указанную почту или свяжемся по телефону.
    </p>

    <form
      class="space-y-5 rounded-2xl border border-graphite/10 bg-white/90 p-6 shadow-sm md:p-8"
      @submit.prevent="onSubmit"
    >
      <div>
        <label class="mb-1.5 block font-montserrat text-sm font-medium text-coal" for="fb-name">
          Имя и фамилия
        </label>
        <input
          id="fb-name"
          v-model.trim="form.full_name"
          type="text"
          required
          autocomplete="name"
          maxlength="200"
          class="w-full rounded-lg border border-graphite/20 bg-white px-4 py-2.5 font-montserrat text-coal outline-none ring-sand/40 transition focus:border-sand focus:ring-2"
        >
      </div>
      <div>
        <label class="mb-1.5 block font-montserrat text-sm font-medium text-coal" for="fb-email">
          Электронная почта
        </label>
        <input
          id="fb-email"
          v-model.trim="form.email"
          type="email"
          required
          autocomplete="email"
          maxlength="255"
          class="w-full rounded-lg border border-graphite/20 bg-white px-4 py-2.5 font-montserrat text-coal outline-none ring-sand/40 transition focus:border-sand focus:ring-2"
        >
      </div>
      <div>
        <label class="mb-1.5 block font-montserrat text-sm font-medium text-coal" for="fb-phone">
          Телефон <span class="font-normal text-graphite">(необязательно)</span>
        </label>
        <input
          id="fb-phone"
          v-model.trim="form.phone"
          type="tel"
          autocomplete="tel"
          maxlength="50"
          class="w-full rounded-lg border border-graphite/20 bg-white px-4 py-2.5 font-montserrat text-coal outline-none ring-sand/40 transition focus:border-sand focus:ring-2"
        >
      </div>
      <div>
        <label class="mb-1.5 block font-montserrat text-sm font-medium text-coal" for="fb-msg">
          Сообщение
        </label>
        <textarea
          id="fb-msg"
          v-model.trim="form.message"
          required
          rows="5"
          maxlength="8000"
          class="w-full resize-y rounded-lg border border-graphite/20 bg-white px-4 py-2.5 font-montserrat text-coal outline-none ring-sand/40 transition focus:border-sand focus:ring-2"
        />
      </div>

      <p v-if="submitError" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 font-montserrat text-sm text-red-800">
        {{ submitError }}
      </p>
      <p v-if="submitOk" class="rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2 font-montserrat text-sm text-emerald-900">
        {{ submitOk }}
      </p>

      <button
        type="submit"
        :disabled="pending"
        class="inline-flex w-full items-center justify-center rounded-lg bg-olive px-5 py-3 font-condensed text-base font-semibold text-white shadow transition hover:bg-olive/90 disabled:cursor-not-allowed disabled:opacity-60 sm:w-auto"
      >
        {{ pending ? 'Отправка…' : 'Отправить' }}
      </button>
    </form>
  </div>
</template>

<script setup lang="ts">
const { submitFeedback } = usePublicApi()

useSeoMeta({
  title: 'Обратная связь',
  description: 'Свяжитесь с магазином Ратник: вопросы по заказу, доставке и товарам.',
})

const form = reactive({
  full_name: '',
  email: '',
  phone: '',
  message: '',
})

const pending = ref(false)
const submitError = ref('')
const submitOk = ref('')

async function onSubmit() {
  submitError.value = ''
  submitOk.value = ''
  pending.value = true
  try {
    const body: { full_name: string; email: string; phone?: string; message: string } = {
      full_name: form.full_name,
      email: form.email,
      message: form.message,
    }
    if (form.phone) {
      body.phone = form.phone
    }
    await submitFeedback(body)
    submitOk.value = 'Сообщение отправлено. Спасибо!'
    form.full_name = ''
    form.email = ''
    form.phone = ''
    form.message = ''
  } catch (e: unknown) {
    const err = e as { data?: { error?: string }; message?: string }
    submitError.value = err.data?.error || err.message || 'Не удалось отправить. Попробуйте позже.'
  } finally {
    pending.value = false
  }
}
</script>
