<template>
  <footer class="mt-auto bg-graphite text-white" role="contentinfo">
    <div
      class="mx-auto grid max-w-container gap-10 px-[clamp(2.5rem,6vw,5rem)] py-14 md:grid-cols-3 md:gap-10"
    >
      <div>
        <h2 class="mb-4 font-condensed text-xl font-bold text-white">
          Навигация
        </h2>
        <ul class="space-y-2 font-montserrat text-sm">
          <li><NuxtLink class="hover:text-sand" to="/">Главная</NuxtLink></li>
          <li><NuxtLink class="hover:text-sand" to="/catalog">Каталог</NuxtLink></li>
          <li><NuxtLink class="hover:text-sand" to="/blog">Блог</NuxtLink></li>
          <li><NuxtLink class="hover:text-sand" to="/about">О компании</NuxtLink></li>
          <li><NuxtLink class="hover:text-sand" to="/contacts">Контакты</NuxtLink></li>
          <li><NuxtLink class="hover:text-sand" to="/buyers">Покупателям</NuxtLink></li>
          <li>
            <NuxtLink class="hover:text-sand" to="/faq">Часто задаваемые вопросы</NuxtLink>
          </li>
        </ul>
      </div>
      <div>
        <h2 class="mb-4 font-condensed text-xl font-bold text-white">
          Контакты
        </h2>
        <ul class="space-y-3 font-montserrat text-sm">
          <li class="flex items-center gap-2">
            <IconsIconPhone class="h-4 w-4 text-sand" />
            <a href="tel:+79000000000" class="hover:text-sand">+7 (900) 000-00-00</a>
          </li>
          <li class="flex items-center gap-2">
            <IconsIconMail class="h-4 w-4 text-sand" />
            <a href="mailto:info@ratnik-tactic.ru" class="hover:text-sand">info@ratnik-tactic.ru</a>
          </li>
          <li class="flex gap-2 pt-2">
            <span class="text-sand">Адрес:</span>
            <span>г. Пенза, ул. Примерная, д. 1</span>
          </li>
        </ul>
        <div class="mt-6 flex gap-4">
          <a href="#" class="text-sand transition hover:text-white" aria-label="ВКонтакте">
            <IconsSocialVk class="h-8 w-8" />
          </a>
          <a href="#" class="text-sand transition hover:text-white" aria-label="Telegram">
            <IconsSocialTelegram class="h-8 w-8" />
          </a>
          <a href="#" class="text-sand transition hover:text-white" aria-label="YouTube">
            <IconsSocialYoutube class="h-8 w-8" />
          </a>
        </div>
      </div>
      <div>
        <h2 class="mb-4 font-condensed text-xl font-bold text-white">
          Юридическая информация
        </h2>
        <ul class="space-y-2 font-montserrat text-sm">
          <li>
            <NuxtLink class="hover:text-sand" to="/privacy">Политика конфиденциальности</NuxtLink>
          </li>
          <li>
            <NuxtLink class="hover:text-sand" to="/offer">Договор оферты</NuxtLink>
          </li>
        </ul>
        <p class="mt-6 font-montserrat text-sm text-white/80">
          © 2026 Ратник
        </p>
      </div>
    </div>
    <div class="border-t border-coal">
      <div
        class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)] py-4 text-center font-montserrat text-xs text-white/70"
      >
        Разработано для ratnik-tactic.ru
      </div>
    </div>
  </footer>
</template>
