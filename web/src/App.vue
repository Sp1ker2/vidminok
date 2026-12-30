<script setup lang="ts">
import { onMounted, ref } from 'vue'
import Api from './Api.vue'
import { start } from './engine'
import List from './List.vue'
import Name from './Name.vue'
import Numbers from './Numbers.vue'

const isDark = () => (document.documentElement.dataset.theme ?? (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light')) === 'dark'
const dark = ref(isDark())
function turn() {
  dark.value = !dark.value
  const theme = dark.value ? 'dark' : 'light'
  document.documentElement.dataset.theme = theme
  try { localStorage.setItem('vidminok-theme', theme) } catch { /* storage is off */ }
}
onMounted(start)

const exact = [['Імена жінок', 97.9], ['Імена чоловіків', 97.6], ['Прізвища жінок', 99.4], ['Прізвища чоловіків', 97.4], ['По батькові', 100]] as const
const percent = (n: number) => `${n.toLocaleString('uk')} %`
</script>

<template>
  <header class="band">
    <a class="brand" href="./">Відмін<b>ок</b></a>
    <nav aria-label="Сторінка"><a href="./docs/">Документація</a><a href="https://sp1ker2.github.io/">Інші проєкти</a><a href="https://github.com/Sp1ker2/vidminok">Код</a></nav>
    <button type="button" @click="turn">{{ dark ? 'Світла тема' : 'Темна тема' }}</button>
  </header>
  <main>
    <Name />
    <Numbers />
    <List />
    <section class="band exact" aria-labelledby="exact">
      <h2 id="exact">Точність 97–100 % на 39 тисячах імен</h2>
      <dl><div v-for="[what, n] in exact" :key="what"><dt>{{ what }}</dt><dd><span class="bar" aria-hidden="true"><i :style="{ width: `${n}%` }"></i></span><span class="n">{{ percent(n) }}</span></dd></div></dl>
      <p>Стільки імен мають усі сім відмінків такі самі, як у словнику <a href="https://github.com/brown-uk/dict_uk">ВЕСУМ</a>. Правила налаштовано за цим же словником, тому на рідкісних іменах поза ним помилок може бути більше. Найчастіше помиляємося в іноземних іменах.</p>
    </section>
    <Api />
  </main>
  <footer class="band">Правила написано на Go. Той самий код працює на сервері й тут, у браузері.</footer>
</template>

<style scoped>
header { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 22px; padding-block: 16px; background: var(--field); color: #fff; }
.brand { font-size: 24px; font-weight: 700; letter-spacing: -.02em; color: inherit; text-decoration: none; margin-right: auto; }
.brand b { color: var(--sun); }
nav { display: flex; gap: 20px; }
nav a { color: inherit; padding: 10px 0; }
header button { background: none; border-color: #ffffff80; color: inherit; }
.exact { background: var(--second); display: grid; gap: 24px; }
dl { margin: 0; display: grid; gap: 12px; }
dl div { display: grid; grid-template-columns: 12em minmax(0, 1fr); gap: 4px 20px; }
dd { margin: 0; display: flex; align-items: center; gap: 14px; font-weight: 700; white-space: nowrap; }
.bar { flex: 1; height: 14px; background: var(--line); }
.bar i { display: block; height: 100%; background: var(--accent); }
.n { width: 4.2em; text-align: right; }
.exact p { max-width: 46em; }
footer { padding-block: 26px; background: var(--deep); color: #ffe3ea; }
@media (max-width: 560px) { dl div { grid-template-columns: minmax(0, 1fr); } }
</style>
