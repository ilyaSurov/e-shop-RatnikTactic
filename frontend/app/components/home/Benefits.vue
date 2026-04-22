<template>
  <section
    class="border-t border-graphite/40 bg-cream py-16"
    aria-labelledby="home-benefits-title"
  >
    <div class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)]">
      <h2 id="home-benefits-title" class="mb-12 text-center font-condensed text-3xl font-bold text-olive lg:text-[32px]">
        Почему выбирают Ратник
      </h2>
      <div
        class="grid grid-cols-1 gap-8 sm:grid-cols-2 lg:grid-cols-4 lg:gap-10"
      >
        <div
          v-for="item in items"
          :key="item.title"
          class="flex h-full flex-col items-center rounded-lg border border-graphite/15 bg-white/60 px-5 py-8 text-center shadow-sm ring-1 ring-graphite/5"
        >
          <div class="mb-5 flex h-16 w-16 shrink-0 items-center justify-center text-olive">
            <component :is="item.icon" class="h-14 w-14" aria-hidden="true" />
          </div>
          <h3 class="font-condensed text-lg font-bold text-olive">
            {{ item.title }}
          </h3>
          <p class="mt-3 font-montserrat text-sm leading-relaxed text-coal/85">
            {{ item.description }}
          </p>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import {
  ShoppingBagIcon,
  ChatBubbleLeftRightIcon,
  BanknotesIcon,
  TruckIcon,
} from '@heroicons/vue/24/outline'

type BenefitItem = {
  title: string
  description: string
  icon: Component
}

const items: BenefitItem[] = [
  {
    title: 'Широкий ассортимент',
    description:
      'Более 5000 товаров: тактическое снаряжение, рюкзаки, обувь, электроника и медицинские изделия.',
    icon: ShoppingBagIcon,
  },
  {
    title: 'Клиентский сервис',
    description:
      'Сложный выбор? Наши специалисты всегда готовы дать профессиональную консультацию и подобрать нужное снаряжение.',
    icon: ChatBubbleLeftRightIcon,
  },
  {
    title: 'Выгодные цены',
    description:
      'Работаем напрямую с крупными производителями. Прямые поставки без лишних посредников и с контролем качества продукции.',
    icon: BanknotesIcon,
  },
  {
    title: 'Доставка по России',
    description:
      'Отправим заказ в любую точку страны удобным для вас способом. Доступны самовывоз и фирменные магазины.',
    icon: TruckIcon,
  },
]
</script>
