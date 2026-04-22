<template>
  <div class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)] pb-20 pt-6">
    <header class="mb-10 max-w-3xl">
      <h1 class="font-condensed text-3xl font-bold text-olive lg:text-[40px]">
        Покупателям
      </h1>
      <p class="mt-4 font-montserrat text-coal/80">
        Доставка по России, самовывоз в Пензе, гарантии на товар и условия возврата — кратко и по делу.
      </p>
    </header>

    <nav
      class="mb-12 flex flex-wrap gap-2 border-b border-graphite/15 pb-4 font-montserrat text-sm"
      aria-label="Разделы для покупателей"
    >
      <a
        href="#dostavka"
        class="rounded-full bg-olive/10 px-4 py-2 text-coal transition hover:bg-sand/25"
      >
        Доставка
      </a>
      <a
        href="#garantii"
        class="rounded-full bg-olive/10 px-4 py-2 text-coal transition hover:bg-sand/25"
      >
        Гарантии
      </a>
      <a
        href="#vozvrat"
        class="rounded-full bg-olive/10 px-4 py-2 text-coal transition hover:bg-sand/25"
      >
        Возврат
      </a>
    </nav>

    <div class="space-y-16">
      <section id="dostavka" class="scroll-mt-28">
        <h2 class="mb-6 font-condensed text-2xl font-bold text-olive">
          Доставка
        </h2>
        <div class="grid gap-10 lg:grid-cols-2 lg:gap-12">
          <article
            class="rounded-2xl border border-graphite/10 bg-white/90 p-6 shadow-sm md:p-8"
            aria-labelledby="buyers-delivery-russia"
          >
            <h3 id="buyers-delivery-russia" class="mb-4 font-condensed text-xl font-bold text-olive">
              По России
            </h3>
            <ul class="space-y-3 font-montserrat text-sm leading-relaxed text-coal/90">
              <li class="flex gap-3">
                <span class="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-sand" />
                <span>
                  Отправляем через проверенные службы (СДЭК, Boxberry, Почта России и др.) — перевозчик
                  подбирается под ваш город, габариты и желаемый срок.
                </span>
              </li>
              <li class="flex gap-3">
                <span class="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-sand" />
                <span>
                  После сборки заказа передаём трекинг. Срок зависит от региона и загрузки службы:
                  обычно от нескольких дней до недели для удалённых направлений.
                </span>
              </li>
              <li class="flex gap-3">
                <span class="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-sand" />
                <span>
                  Упаковка усилена под тактическое снаряжение: жёсткие коробки, амортизация и маркировка.
                </span>
              </li>
            </ul>
          </article>

          <article
            class="rounded-2xl border border-graphite/10 bg-olive/5 p-6 md:p-8"
            aria-labelledby="buyers-pickup"
          >
            <h3 id="buyers-pickup" class="mb-4 font-condensed text-xl font-bold text-olive">
              Самовывоз в Пензе
            </h3>
            <p class="font-montserrat text-sm leading-relaxed text-coal/90">
              Заберите заказ без курьера: заранее согласуем время и проверим комплектацию на месте.
              Адрес и график — в разделе
              <NuxtLink to="/contacts" class="font-semibold text-sand underline-offset-2 hover:underline">Контакты</NuxtLink>.
            </p>
            <p class="mt-4 font-montserrat text-sm leading-relaxed text-coal/90">
              На самовывоз действуют те же гарантии; при необходимости поможем с примеркой или заменой до отгрузки.
            </p>
          </article>

          <article
            class="rounded-2xl border border-graphite/10 bg-white/90 p-6 shadow-sm md:p-8 lg:col-span-2"
            aria-labelledby="buyers-cost"
          >
            <h3 id="buyers-cost" class="mb-4 font-condensed text-xl font-bold text-olive">
              Стоимость и получение
            </h3>
            <p class="font-montserrat text-sm leading-relaxed text-coal/90">
              Стоимость доставки зависит от веса, объёма и тарифа перевозчика. Итог виден при оформлении или
              уточняется менеджером для нестандартных отправок. При получении осмотрите упаковку и комплектацию
              при курьере или на пункте выдачи — при повреждении зафиксируйте это и свяжитесь с нами.
            </p>
            <p class="mt-4 font-montserrat text-sm text-graphite">
              Подробнее о типичных ситуациях — в
              <NuxtLink to="/faq" class="font-semibold text-sand underline-offset-2 hover:underline">частых вопросах</NuxtLink>.
            </p>
          </article>
        </div>
      </section>

      <section id="garantii" class="scroll-mt-28 border-t border-graphite/15 pt-16">
        <h2 class="mb-6 font-condensed text-2xl font-bold text-olive">
          Гарантии
        </h2>
        <div class="grid gap-8 md:grid-cols-2">
          <article class="rounded-2xl border border-graphite/10 bg-white/90 p-6 shadow-sm md:p-8">
            <h3 class="mb-3 font-condensed text-lg font-bold text-coal">
              Законная гарантия и качество
            </h3>
            <p class="font-montserrat text-sm leading-relaxed text-coal/90">
              На технически сложные и отдельные категории товаров распространяется гарантия производителя в рамках
              законодательства РФ. Срок и условия указаны в документации к изделию или на сайте бренда.
            </p>
          </article>
          <article class="rounded-2xl border border-graphite/10 bg-white/90 p-6 shadow-sm md:p-8">
            <h3 class="mb-3 font-condensed text-lg font-bold text-coal">
              Рекламация и брак
            </h3>
            <p class="font-montserrat text-sm leading-relaxed text-coal/90">
              Если обнаружен заводской дефект или несоответствие заявленным характеристикам, сохраните упаковку,
              опишите проблему и приложите фото — рассмотрим обращение и предложим ремонт, замену или возврат в
              соответствии с законом и политикой бренда.
            </p>
          </article>
        </div>
      </section>

      <section id="vozvrat" class="scroll-mt-28 border-t border-graphite/15 pt-16">
        <h2 class="mb-6 font-condensed text-2xl font-bold text-olive">
          Возврат и обмен
        </h2>
        <div class="space-y-6 font-montserrat text-sm leading-relaxed text-coal/90">
          <p>
            Товар надлежащего качества можно вернуть в течение <strong class="text-coal">14 дней</strong>, если он не
            использовался, сохранены товарный вид, потребительские свойства, пломбы и документы — при отсутствии
            исключений для вашей категории по закону.
          </p>
          <p>
            Для возврата свяжитесь с нами через
            <NuxtLink to="/contacts" class="font-semibold text-sand underline-offset-2 hover:underline">контакты</NuxtLink>
            или личный кабинет: укажите номер заказа и причину. Нестандартные и персонализированные позиции могут не
            подлежать возврату — уточняется до покупки.
          </p>
          <p class="text-graphite">
            Деньги возвращаются тем же способом, что и оплата, в сроки, установленные законом и банком/платёжным сервисом.
          </p>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
useSeoMeta({
  title: 'Покупателям',
  description: 'Доставка, гарантии и возврат в магазине Ратник Тактик: условия для покупателей.',
})
</script>
