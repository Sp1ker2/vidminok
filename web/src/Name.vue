<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ask, start, state, type Case, type Name } from './engine'

const cases: { id: Case; name: string; ask: string; say: [string, string] }[] = [
  { id: 'nominative', name: 'Називний', ask: 'хто?', say: ['Це', ''] },
  { id: 'genitive', name: 'Родовий', ask: 'кого?', say: ['Лист від', ''] },
  { id: 'dative', name: 'Давальний', ask: 'кому?', say: ['Дякую', ''] },
  { id: 'accusative', name: 'Знахідний', ask: 'кого?', say: ['Запрошую', ''] },
  { id: 'instrumental', name: 'Орудний', ask: 'ким?', say: ['Пишаюся', ''] },
  { id: 'locative', name: 'Місцевий', ask: 'на кому?', say: ['Усе тримається на', ''] },
  { id: 'vocative', name: 'Кличний', ask: 'звертання', say: ['', ' вітаю!'] },
]

const full = ref('Марія Коваленко')
const gender = ref<'' | 'm' | 'f'>('')
const at = ref(0)
// The answer for the first name is here at once, before the engine has come.
const name = ref<Name>({
  family: 'Коваленко', given: 'Марія', patronymic: '', gender: 'f', greeting: 'Шановна Маріє',
  cases: { nominative: 'Коваленко Марія', genitive: 'Коваленко Марії', dative: 'Коваленко Марії', accusative: 'Коваленко Марію', instrumental: 'Коваленко Марією', locative: 'Коваленко Марії', vocative: 'Коваленко Маріє' },
})
const problem = ref('')
const unsure = ref(false)

watch([full, gender, state], () => {
  const r = ask<Name>('/v1/name', { full: full.value, gender: gender.value })
  if (!r) return
  problem.value = r.ok ? '' : r.message
  unsure.value = !r.ok && r.code === 'unknown_gender'
  if (unsure.value) problem.value = 'За цим ім’ям не видно, чоловік це чи жінка. Оберіть.'
  if (r.ok) name.value = r.data
})
watch(full, () => { gender.value = '' })
const asksGender = computed(() => unsure.value || !!gender.value)

/** Splits every word into what stays and what the case has changed. */
const words = (id: Case) => {
  const from = name.value.cases.nominative.split(' ')
  return name.value.cases[id].split(' ').map((word, i) => {
    const base = from[i] ?? ''
    let n = 0
    while (n < word.length && word[n] === base[n]) n++
    return { stem: word.slice(0, n), end: word.slice(n) }
  })
}
const now = computed(() => cases[at.value]!)

// Shows all the cases once, in less than five seconds, and leaves the choice to the person.
let timer = 0
const stop = () => clearInterval(timer)
onMounted(() => {
  if (matchMedia('(prefers-reduced-motion: reduce)').matches) { at.value = 6; return }
  timer = window.setInterval(() => { if (at.value < 6) at.value++; else stop() }, 700)
})
onBeforeUnmount(stop)
function pick(i: number) { stop(); at.value = i }
</script>

<template>
  <section class="band name" aria-labelledby="title">
    <h1 id="title">Імена, числа й суми українською в потрібній формі</h1>
    <div class="say">
      <p class="big">
        <template v-if="now.say[0]">{{ now.say[0] }}&nbsp;</template><Transition name="turn" mode="out-in"><span :key="now.id + name.cases[now.id]" class="who"><template v-for="(w, i) in words(now.id)" :key="i">{{ i ? ' ' : '' }}<span class="word">{{ w.stem }}<mark v-if="w.end">{{ w.end }}</mark><template v-if="now.id === 'vocative' && i === words(now.id).length - 1">,</template></span></template></span></Transition>{{ now.say[1] }}
      </p>
    </div>
    <div class="ask">
      <label for="full">Ваше ім’я, прізвище чи по батькові</label>
      <input id="full" v-model="full" maxlength="100" autocomplete="off" spellcheck="false" :aria-invalid="!!problem" aria-describedby="problem" @focus="stop" />
      <div v-if="asksGender" class="seg" role="group" aria-label="Чоловік чи жінка">
        <button type="button" :aria-pressed="gender === 'm'" @click="gender = 'm'">Чоловік</button>
        <button type="button" :aria-pressed="gender === 'f'" @click="gender = 'f'">Жінка</button>
      </div>
      <p id="problem" class="problem" role="status">
        <template v-if="problem">{{ problem }}</template>
        <template v-else-if="state === 'failed'">Не вдалося завантажити правила. <button type="button" class="again" @click="start">Спробувати ще раз</button></template>
        <template v-else>Звертання в листі: {{ name.greeting }}!</template>
      </p>
    </div>
    <ol class="cases">
      <li v-for="(c, i) in cases" :key="c.id">
        <button type="button" :aria-pressed="i === at" @click="pick(i)">
          <span class="which">{{ c.name }}, {{ c.ask }}</span>
          <span class="form"><template v-for="(w, k) in words(c.id)" :key="k">{{ k ? ' ' : '' }}{{ w.stem }}<b v-if="w.end">{{ w.end }}</b></template></span>
        </button>
      </li>
    </ol>
  </section>
</template>

<style scoped>
.name { background: var(--field); color: #fff; display: grid; gap: clamp(20px, 3vw, 34px); padding-top: 8px; }
h1 { font-size: clamp(20px, 2.4vw, 28px); font-weight: 500; line-height: 1.2; max-width: 24em; }
.say { min-height: clamp(150px, 21vw, 290px); display: grid; align-items: center; }
.big { font-size: clamp(38px, 8.2vw, 116px); font-weight: 700; line-height: 1.08; letter-spacing: -.035em; overflow-wrap: anywhere; }
.who, .word { display: inline-block; max-width: 100%; }
.word { white-space: pre-wrap; }
.big mark { background: none; color: var(--sun); }
.turn-enter-active { transition: transform .28s cubic-bezier(.2, .9, .3, 1.2), opacity .2s; }
.turn-leave-active { transition: transform .1s ease-in, opacity .1s; }
.turn-enter-from { transform: translateY(.28em) rotate(1.2deg); opacity: 0; }
.turn-leave-to { transform: translateY(-.18em); opacity: 0; }
.ask { display: flex; flex-wrap: wrap; gap: 10px 14px; align-items: center; }
.ask label { flex-basis: 100%; }
.ask input { flex: 1 1 260px; max-width: 560px; font-size: 20px; padding: 13px 18px; border: 0; border-radius: 12px; background: #fff; color: #1d1014; }
.ask input:focus-visible { outline: 4px solid var(--sun); outline-offset: 0; }
.problem { flex: 1 1 260px; min-height: 1.5em; font-size: 17px; }
.again { background: none; border: 0; padding: 4px 0; color: inherit; text-decoration: underline; }
.seg { display: flex; gap: 4px; padding: 4px; border-radius: 12px; background: #0003; }
.seg button { border: 0; background: none; color: inherit; padding: 9px 16px; border-radius: 9px; }
.seg button[aria-pressed='true'] { background: #fff; color: #1d1014; }
.cases { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(7, 1fr); gap: 0 20px; }
.cases button { width: 100%; height: 100%; min-height: 66px; display: grid; align-content: start; gap: 2px; padding: 10px 0 12px; border: 0; border-top: 2px solid #ffffff4d; border-radius: 0; background: none; color: inherit; text-align: left; transition: border-color .25s; }
.cases button:hover { border-color: #fff; }
.cases button[aria-pressed='true'] { border-color: var(--sun); background: none; color: inherit; }
.which { font-size: 14px; color: #ffe3ea; }
.form { font-size: 18px; font-weight: 500; overflow-wrap: anywhere; }
.form b { color: var(--sun); font-weight: 700; }
@media (max-width: 1150px) { .cases { grid-template-columns: repeat(4, 1fr); } }
@media (max-width: 760px) { .cases { grid-template-columns: 1fr 1fr; } }
@media (max-width: 520px) { .cases { grid-template-columns: minmax(0, 1fr); } .cases button { grid-template-columns: 8.6em minmax(0, 1fr); min-height: 48px; align-items: baseline; } .form { font-size: 16px; } }
@media (prefers-reduced-motion: reduce) { .turn-enter-active, .turn-leave-active { transition: none; } .turn-enter-from, .turn-leave-to { transform: none; } }
</style>
