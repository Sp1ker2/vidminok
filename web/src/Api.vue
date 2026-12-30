<script setup lang="ts">
import { computed, ref } from 'vue'

const samples = {
  curl: `curl -G "$SERVER/v1/name" \\
  --data-urlencode "full=Марія Коваленко"`,
  JavaScript: `const query = new URLSearchParams({ full: 'Марія Коваленко' })
const name = await (await fetch(\`\${SERVER}/v1/name?\${query}\`)).json()

console.log(name.greeting) // Шановна Маріє`,
  Python: `import httpx

name = httpx.get(f'{SERVER}/v1/name', params={'full': 'Марія Коваленко'}).json()
print(name['cases']['dative'])  # Коваленко Марії`,
}
const tab = ref<keyof typeof samples>('JavaScript')
const copied = ref(false)
async function copy() {
  try { await navigator.clipboard.writeText(samples[tab.value]); copied.value = true; setTimeout(() => (copied.value = false), 1500) } catch { /* not allowed */ }
}
const routes = [
  ['GET /v1/name', 'сім відмінків і звертання'], ['POST /v1/names', 'до 100 імен за раз'], ['GET /v1/count', 'слово до числа'],
  ['GET /v1/number', 'число словами'], ['GET /v1/money', 'сума словами: ₴, $, €'], ['POST /v1/keys', 'ключ без реєстрації'],
]
const label = computed(() => (copied.value ? 'Скопійовано' : 'Копіювати'))
</script>

<template>
  <section class="band api" aria-labelledby="api">
    <h2 id="api">Те саме вміє ваша програма</h2>
    <div class="both">
      <div>
        <p>60 запитів за хвилину без ключа, 600 з ключем. Ключ видає один запит, пошти не треба. Сервер не записує імена.</p>
        <ul><li v-for="[path, what] in routes" :key="path"><code>{{ path }}</code> {{ what }}</li></ul>
        <a class="go" href="./docs/">Документація API</a>
      </div>
      <div class="code">
        <div class="tabs">
          <button v-for="(_, id) in samples" :key="id" type="button" :aria-pressed="tab === id" @click="tab = id">{{ id }}</button>
          <button type="button" class="copy" @click="copy">{{ label }}</button>
        </div>
        <pre tabindex="0" aria-label="Приклад">{{ samples[tab] }}</pre>
      </div>
    </div>
  </section>
</template>

<style scoped>
.api { background: var(--deep); color: #fff; display: grid; gap: 22px; }
.both { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 3fr); gap: 28px 48px; align-items: start; }
.both > div:first-child { display: grid; gap: 18px; justify-items: start; }
ul { list-style: none; margin: 0; padding: 0; width: 100%; }
li { padding: 7px 0; border-bottom: 1px solid #ffffff2e; }
li code { display: inline-block; min-width: 10.5em; color: var(--sun); font: 15px/1.6 ui-monospace, Menlo, Consolas, monospace; }
.go { background: var(--sun); border-color: var(--sun); color: #2a1a00; }
.code { background: #0000004d; border-radius: 12px; overflow: hidden; }
.tabs { display: flex; flex-wrap: wrap; }
.tabs button { background: none; border: 0; border-bottom: 3px solid transparent; border-radius: 0; color: #fff; }
.tabs button[aria-pressed='true'] { border-color: var(--sun); background: none; color: #fff; }
.copy { margin-left: auto; min-width: 8em; }
pre { margin: 0; padding: 18px 20px 24px; min-height: 190px; overflow: auto; font: 15px/1.6 ui-monospace, Menlo, Consolas, monospace; }
@media (max-width: 860px) { .both { grid-template-columns: minmax(0, 1fr); } }
</style>
