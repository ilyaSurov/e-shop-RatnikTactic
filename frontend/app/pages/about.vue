<template>
  <div class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)] pb-20 pt-6">
    <header class="mb-12 max-w-3xl">
      <p class="mb-2 font-montserrat text-xs uppercase tracking-[0.2em] text-sand">
        Ратник Тактик
      </p>
      <h1 class="font-condensed text-3xl font-bold text-olive lg:text-[40px]">
        О компании
      </h1>
      <p class="mt-4 font-montserrat text-lg leading-relaxed text-coal/85">
        Мы собираем проверенное тактическое снаряжение и экипировку для тех, кто ценит надёжность в поле,
        на стрельбище и в повседневной городской среде.
      </p>
    </header>

    <section class="mb-16 grid gap-10 lg:grid-cols-2 lg:items-center lg:gap-14">
      <div class="space-y-4 font-montserrat leading-relaxed text-coal/90">
        <p>
          «Ратник Тактик» вырос из небольшой команды единомышленников: практикующих инструкторов, стрелков
          и людей с опытом силовых структур. Мы сами носим и тестируем то, что продаём: от базового слоя
          до разгрузочных систем и аксессуаров под конкретные задачи.
        </p>
        <p>
          Наша цель — не «завалить витрину», а предложить сбалансированный ассортимент: понятные бренды,
          прозрачные характеристики и честные сроки. Если позиция требует консультации, мы поможем подобрать
          размер, совместимость и комплект под ваш сценарий.
        </p>
      </div>
      <PublicImageSlot
        src="/images/about/hero.jpg"
        alt="Команда и снаряжение Ратник Тактик"
        caption=""
      />
    </section>

    <section
      class="mb-16 rounded-2xl border border-graphite/10 bg-white/80 p-8 shadow-sm md:p-10"
      aria-labelledby="about-values"
    >
      <h2 id="about-values" class="mb-6 font-condensed text-2xl font-bold text-olive">
        Как мы работаем
      </h2>
      <ul class="grid gap-6 font-montserrat text-coal/90 md:grid-cols-3 md:gap-8">
        <li class="rounded-xl bg-cream/80 p-5 ring-1 ring-graphite/10">
          <h3 class="mb-2 font-condensed text-lg font-bold text-coal">
            Отбор и склад
          </h3>
          <p class="text-sm leading-relaxed">
            Поставки от официальных дистрибьюторов, контроль условий хранения и отгрузка без сюрпризов
            по комплектации.
          </p>
        </li>
        <li class="rounded-xl bg-cream/80 p-5 ring-1 ring-graphite/10">
          <h3 class="mb-2 font-condensed text-lg font-bold text-coal">
            Поддержка клиента
          </h3>
          <p class="text-sm leading-relaxed">
            Помогаем с размерами и совместимостью, отвечаем на вопросы по заказу и доставке — см. также
            <NuxtLink to="/faq" class="font-semibold text-sand underline-offset-2 hover:underline">
              раздел FAQ
            </NuxtLink>.
          </p>
        </li>
        <li class="rounded-xl bg-cream/80 p-5 ring-1 ring-graphite/10">
          <h3 class="mb-2 font-condensed text-lg font-bold text-coal">
            Развитие
          </h3>
          <p class="text-sm leading-relaxed">
            Расширяем линейки по запросам практиков и обратной связи — рассказываем о новинках
            в <NuxtLink to="/blog" class="font-semibold text-sand underline-offset-2 hover:underline">блоге</NuxtLink>.
          </p>
        </li>
      </ul>
    </section>

    <section class="mb-16 grid gap-10 lg:grid-cols-2 lg:gap-14">
      <PublicImageSlot
        src="/images/about/showroom.jpg"
        alt="Шоурум или торговый зал"
        caption=""
      />
      <div class="space-y-4 font-montserrat leading-relaxed text-coal/90">
        <h2 class="font-condensed text-2xl font-bold text-olive">
          Загляните к нам
        </h2>
        <p>
          В Пензе вы можете забрать заказ самовывозом и посмотреть ключевые позиции «вживую». График и адрес
          уточняйте в разделе
          <NuxtLink to="/contacts" class="font-semibold text-sand underline-offset-2 hover:underline">Контакты</NuxtLink>
          — мы подскажем удобное время и наличие интересующих моделей.
        </p>
        <p>
          Для регионов работаем с проверенными службами доставки: аккуратно упаковываем, страхуем ценное
          и сопровождаем отправку до получения.
        </p>
      </div>
    </section>

    <section class="grid gap-10 lg:grid-cols-2 lg:items-start lg:gap-14">
      <div class="space-y-4 font-montserrat leading-relaxed text-coal/90">
        <h2 class="font-condensed text-2xl font-bold text-olive">
          Люди проекта
        </h2>
        <p>
          За витриной стоят те, кто сам проходит учения, соревнования и будни с нагрузкой на снаряжении.
          Мы верим в долгий сервис вещей и в честный диалог: если модель не подошла, подберем альтернативу.
        </p>
      </div>
      <PublicImageSlot
        src="/images/about/team.jpg"
        alt="Коллектив Ратник Тактик"
        caption=""
      />
    </section>

    <AboutBrandsSlider v-if="brandList.length" :items="brandList" />
  </div>
</template>

<script setup lang="ts">
import type { Brand } from '~/types/api'

const { getBrands } = usePublicApi()

const { data: brands } = await useAsyncData('about-brands', async () => {
  try {
    return await getBrands()
  } catch {
    return [] as Brand[]
  }
}, { default: () => [] as Brand[] })

const brandList = computed(() => brands.value ?? [])

useSeoMeta({
  title: 'О компании',
  description: 'Ратник Тактик: тактическое снаряжение, подбор экипировки, самовывоз в Пензе и доставка по России.',
})
</script>
