<template>
  <div class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)] pb-20 pt-6">
    <header class="mb-12 max-w-3xl">
      <h1 class="font-condensed text-3xl font-bold text-olive lg:text-[40px]">
        Контакты
      </h1>
      <p class="mt-4 font-montserrat text-coal/80">
        Свяжитесь с нами по телефону, почте или напишите в мессенджер — ответим в рабочее время и поможем с заказом.
      </p>
    </header>

    <div class="grid gap-10 lg:grid-cols-2 lg:gap-14">
      <div class="space-y-8">
        <section
          class="rounded-2xl border border-graphite/10 bg-white/90 p-6 shadow-sm md:p-8"
          aria-labelledby="contacts-direct"
        >
          <h2 id="contacts-direct" class="mb-5 font-condensed text-xl font-bold text-olive">
            Связь напрямую
          </h2>
          <ul class="space-y-4 font-montserrat text-coal">
            <li class="flex items-start gap-3">
              <IconsIconPhone class="mt-0.5 h-5 w-5 shrink-0 text-sand" />
              <div>
                <p class="text-xs uppercase tracking-wide text-graphite">
                  Телефон
                </p>
                <a
                  href="tel:+79000000000"
                  class="text-lg font-semibold text-olive transition hover:text-sand"
                >
                  +7 (900) 000-00-00
                </a>
              </div>
            </li>
            <li class="flex items-start gap-3">
              <IconsIconMail class="mt-0.5 h-5 w-5 shrink-0 text-sand" />
              <div>
                <p class="text-xs uppercase tracking-wide text-graphite">
                  Электронная почта
                </p>
                <a
                  href="mailto:info@ratnik-tactic.ru"
                  class="text-lg font-semibold text-olive transition hover:text-sand"
                >
                  info@ratnik-tactic.ru
                </a>
              </div>
            </li>
          </ul>
        </section>

        <section
          class="rounded-2xl border border-graphite/10 bg-olive/5 p-6 md:p-8"
          aria-labelledby="contacts-hours"
        >
          <h2 id="contacts-hours" class="mb-4 font-condensed text-xl font-bold text-olive">
            Режим работы
          </h2>
          <dl class="space-y-3 font-montserrat text-sm text-coal/90">
            <div class="flex justify-between gap-4 border-b border-graphite/10 pb-2">
              <dt>Пн — Пт</dt>
              <dd class="font-medium text-coal">
                10:00 — 19:00
              </dd>
            </div>
            <div class="flex justify-between gap-4 border-b border-graphite/10 pb-2">
              <dt>Сб</dt>
              <dd class="font-medium text-coal">
                11:00 — 17:00
              </dd>
            </div>
            <div class="flex justify-between gap-4">
              <dt>Вс</dt>
              <dd class="font-medium text-coal/70">
                выходной
              </dd>
            </div>
          </dl>
          <p class="mt-4 text-xs text-graphite">
            Время московское. Перед визитом лучше позвонить — уточним наличие и примем заказ к выдаче.
          </p>
        </section>
      </div>

      <div class="space-y-8">
        <section
          class="rounded-2xl border border-graphite/10 bg-white/90 p-6 shadow-sm md:p-8"
          aria-labelledby="contacts-address"
        >
          <h2 id="contacts-address" class="mb-4 font-condensed text-xl font-bold text-olive">
            Адрес и самовывоз
          </h2>
          <p class="font-montserrat leading-relaxed text-coal/90">
            <span class="font-semibold text-coal">г. Пенза, ул Пушкина 137</span><br>
            Вход со стороны парковки — табличка «Ратник Тактик». Код домофона и ориентиры сообщим по телефону.
          </p>
          <div
            class="mt-6 overflow-hidden rounded-xl border border-graphite/20"
            aria-label="Карта с адресом магазина"
          >
            <iframe
              class="h-[320px] w-full sm:h-[360px]"
              src="https://yandex.ru/map-widget/v1/?z=16&text=%D0%B3.%20%D0%9F%D0%B5%D0%BD%D0%B7%D0%B0%2C%20%D1%83%D0%BB%20%D0%9F%D1%83%D1%88%D0%BA%D0%B8%D0%BD%D0%B0%20137"
              title="Яндекс Карта: г. Пенза, ул Пушкина 137"
              loading="lazy"
              referrerpolicy="no-referrer-when-downgrade"
            />
          </div>
        </section>

        <section
          class="rounded-2xl border border-graphite/10 bg-white/90 p-6 shadow-sm md:p-8"
          aria-labelledby="contacts-social"
        >
          <h2 id="contacts-social" class="mb-4 font-condensed text-xl font-bold text-olive">
            Соцсети
          </h2>
          <p class="mb-4 font-montserrat text-sm text-coal/80">
            Новости, обзоры и ответы на частые вопросы — подпишитесь, чтобы не пропустить акции и поступления.
          </p>
          <div class="flex flex-wrap gap-4">
            <a
              href="#"
              class="inline-flex items-center gap-2 rounded-lg bg-graphite/5 px-4 py-2 font-montserrat text-sm font-medium text-olive ring-1 ring-graphite/15 transition hover:bg-sand/20"
              aria-label="ВКонтакте"
            >
              <IconsSocialVk class="h-6 w-6 text-sand" />
              ВКонтакте
            </a>
            <a
              href="#"
              class="inline-flex items-center gap-2 rounded-lg bg-graphite/5 px-4 py-2 font-montserrat text-sm font-medium text-olive ring-1 ring-graphite/15 transition hover:bg-sand/20"
              aria-label="Telegram"
            >
              <IconsSocialTelegram class="h-6 w-6 text-sand" />
              Telegram
            </a>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
useSeoMeta({
  title: 'Контакты',
  description: 'Телефон, email, адрес самовывоза: г. Пенза, ул Пушкина 137, и режим работы магазина Ратник Тактик.',
})
</script>
