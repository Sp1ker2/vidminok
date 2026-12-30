<script setup lang="ts">
import { computed, ref } from 'vue'
import { ask, type Name } from './engine'

const text = ref('Шевчук Олександр Петрович\nОльга Заярна\nІлля Кравець\nЛюбов Гончар\nСаша Мельник')
const lines = computed(() => text.value.split('\n').map((l) => l.trim()).filter(Boolean))
const rows = computed(() => {
  const all = lines.value.slice(0, 100)
  if (!all.length) return []
  const r = ask<{ names: { name: Name | null; error: string }[] }>('/v1/names', {}, { names: all.map((full) => ({ full })) })
  return r?.ok ? all.map((full, i) => ({ full, ...r.data.names[i]! })) : []
})
// A cell that begins with = or + would run as a formula in Excel, but here are only letters: the API lets nothing else through.
function save() {
  const table = [['Ім’я', 'Звертання', 'Кому', 'Помилка'], ...rows.value.map((r) => [r.name ? r.name.cases.nominative : '', r.name?.greeting ?? '', r.name?.cases.dative ?? '', r.error])]
  const url = URL.createObjectURL(new Blob(['\ufeff' + table.map((r) => r.map((c) => `"${c.replaceAll('"', '""')}"`).join(';')).join('\r\n')], { type: 'text/csv' }))
  Object.assign(document.createElement('a'), { href: url, download: 'звертання.csv' }).click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
</script>

<template>
  <section class="band list" aria-labelledby="list">
    <h2 id="list">Список клієнтів перетворюється на готові звертання</h2>
    <p>Вставте до 100 імен, кожне з нового рядка. Вони не залишають ваш браузер.</p>
    <div class="both">
      <textarea v-model="text" rows="10" spellcheck="false" aria-label="Імена, кожне з нового рядка"></textarea>
      <div class="out">
        <table>
          <thead><tr><th scope="col">Звертання</th><th scope="col">Кому</th></tr></thead>
          <tbody>
            <tr v-for="(r, i) in rows" :key="i">
              <template v-if="r.name"><td>{{ r.name.greeting }}</td><td>{{ r.name.cases.dative }}</td></template>
              <td v-else colspan="2" class="bad">{{ r.full }}: {{ r.error.replace(/: додайте.*/, '') }}</td>
            </tr>
          </tbody>
        </table>
        <p v-if="lines.length > 100" class="bad">Показано перші 100 із {{ lines.length }}.</p>
      </div>
    </div>
    <button type="button" class="go" :disabled="!rows.length" @click="save">Завантажити таблицю</button>
  </section>
</template>

<style scoped>
.list { display: grid; gap: 18px; justify-items: start; }
.both { width: 100%; display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 3fr); gap: 24px; }
textarea { width: 100%; resize: vertical; padding: 14px 16px; border: 2px solid var(--line); border-radius: 12px; background: var(--paper); color: inherit; font: inherit; line-height: 1.75; }
.out { max-height: 460px; overflow: auto; }
table { width: 100%; border-collapse: collapse; }
th { text-align: left; font-weight: 500; color: var(--soft); }
th, td { padding: 9px 14px 9px 0; border-bottom: 1px solid var(--line); vertical-align: top; overflow-wrap: anywhere; }
td:first-child { font-weight: 600; }
td.bad { font-weight: 400; }
@media (max-width: 720px) { .both { grid-template-columns: minmax(0, 1fr); } }
</style>
