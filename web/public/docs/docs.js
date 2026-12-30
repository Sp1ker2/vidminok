// Draws openapi.json as a page. No libraries: the description is small, and so is this.
const $ = (name, props = {}, ...inside) => {
  const e = document.createElement(name)
  for (const [k, v] of Object.entries(props)) if (k in e && k !== 'list') e[k] = v; else e.setAttribute(k, v)
  e.append(...inside.filter((x) => x !== null && x !== undefined))
  return e
}
const doc = await (await fetch('openapi.json')).json()
const see = (x) => (x?.$ref ? see(x.$ref.slice(2).split('/').reduce((at, k) => at[k], doc)) : x)
const one = (type) => [type].flat().filter((t) => t !== 'null')[0]

/** A value that fits the schema, made of the examples of its fields. */
function example(schema) {
  const s = see(schema) ?? {}
  if (s.example !== undefined) return s.example
  if (s.examples) return s.examples[0]
  if (s.enum) return s.enum[0]
  if (s.const !== undefined) return s.const
  if (s.allOf) return Object.assign({}, ...s.allOf.map(example))
  if (s.oneOf ?? s.anyOf) return example((s.oneOf ?? s.anyOf)[0])
  if (s.properties) return Object.fromEntries(Object.entries(s.properties).map(([k, v]) => [k, example(v)]))
  return { array: s.items ? [example(s.items)] : [], object: {}, string: '', integer: 1, number: 1.5, boolean: true }[one(s.type)] ?? null
}
const names = { string: 'рядок', integer: 'ціле число', number: 'число', boolean: 'так або ні', array: 'список', object: 'об’єкт' }
const kind = (s) => (s.const !== undefined ? JSON.stringify(s.const) : s.enum ? s.enum.map((v) => JSON.stringify(v)).join(', ') : names[one(s.type)] ?? 'об’єкт') + ([s.type].flat().includes('null') || choice(s)?.some((v) => v.type === 'null') ? ' або null' : '')
/** What the value may be: one of several things. */
function choice(s) { return s.oneOf ?? s.anyOf }

function fields(schema, before = '', deep = 0) {
  const s = see(schema) ?? {}
  if (one(s.type) === 'array') return fields(s.items, `${before}[]`, deep)
  const ways = choice(s)?.map(see).filter((v) => v.type !== 'null')
  if (ways) return ways.flatMap((v) => [...(ways.length > 1 && v.title ? [[`${before}: ${v.title}`, 'один із варіантів', v.description ?? '']] : []), ...fields(v, before, deep)])
  const all = s.allOf ? Object.assign({}, ...s.allOf.map((p) => see(p).properties)) : s.properties
  if (!all || deep > 3) return []
  return Object.entries(all).flatMap(([k, v]) => {
    const f = see(v)
    const name = before ? `${before}.${k}` : k
    return [[name, kind(f) + (s.required?.includes(k) ? '' : ', не обов’язково'), v.description ?? f.description ?? ''], ...fields(f, name, deep + 1)]
  })
}
const table = (rows) => $('dl', { className: 'fields' }, ...rows.flatMap(([name, type, text]) => [$('dt', {}, name, $('small', {}, type)), $('dd', {}, text)]))

// On a published page there is no server behind the site: then the examples show the address of one's own.
const alive = !location.hostname.endsWith('.github.io') && (await fetch(doc['x-alive'], { cache: 'no-store' }).then((r) => r.ok && !r.headers.get('content-type')?.includes('text/html'), () => false))
const base = alive ? location.origin : doc.servers[0].url
let key = ''

function samples(verb, path, op) {
  const url = base + path.replace(/\{(\w+)\}/g, (_, n) => value(op, n)) + query(op)
  const body = see(op.requestBody)?.content?.['application/json']
  const json = body ? JSON.stringify(body.example ?? example(body.schema), null, 2) : ''
  const secret = op.security?.some((s) => 'key' in s)
  const cookie = !secret && op.security?.map((s) => doc.components.securitySchemes[Object.keys(s)[0]]).find((s) => s.in === 'cookie')?.name
  const own = params(op).filter((p) => p.in === 'header').map((p) => [p.name, p.example ?? example(p.schema)])
  const V = verb.toUpperCase()
  const python = json.replace(/\btrue\b/g, 'True').replace(/\bfalse\b/g, 'False').replace(/\bnull\b/g, 'None')
  return {
    curl: [`curl ${verb === 'get' ? '' : `-X ${V} `}'${url}'`, secret && `-H "Authorization: Bearer $KEY"`, cookie && `-b "${cookie}=$COOKIE"`, ...own.map(([k, v]) => `-H '${k}: ${v}'`), json && `-H 'Content-Type: application/json'`, json && `-d '${json.replaceAll("'", "'\\''")}'`].filter(Boolean).join(' \\\n  '),
    JavaScript: `const answer = await fetch('${url}'${verb === 'get' && !secret && !own.length ? '' : `, {${[verb !== 'get' && `\n  method: '${V}',`, (secret || json || own.length) && `\n  headers: { ${[secret && 'Authorization: `Bearer ${KEY}`', ...own.map(([k, v]) => `'${k}': '${v}'`), json && `'Content-Type': 'application/json'`].filter(Boolean).join(', ')} },`, json && `\n  body: JSON.stringify(${json.replaceAll('\n', '\n  ')}),`].filter(Boolean).join('')}\n}`})\nif (!answer.ok) throw new Error((await answer.text()) || answer.statusText)\n${answers(op) ? 'console.log(await answer.json())' : 'console.log(answer.status)'}`,
    Python: `import httpx\n\nanswer = httpx.${verb === 'delete' ? 'delete' : verb}(\n    '${url}',${secret || own.length ? `\n    headers={${[secret && "'Authorization': f'Bearer {KEY}'", ...own.map(([k, v]) => `'${k}': '${v}'`)].filter(Boolean).join(', ')}},` : ''}${cookie ? `\n    cookies={'${cookie}': COOKIE},` : ''}${json ? `\n    json=${python.replaceAll('\n', '\n    ')},` : ''}\n)\nanswer.raise_for_status()\nprint(${answers(op) ? 'answer.json()' : 'answer.status_code'})`,
  }
}
const params = (op) => (op.parameters ?? []).map(see)
const value = (op, name) => { const p = params(op).find((p) => p.name === name); return encodeURIComponent(p?.example ?? example(p?.schema) ?? '') }
const query = (op) => { const all = params(op).filter((p) => p.in === 'query' && (p.required || p.example !== undefined)); return all.length ? `?${all.map((p) => `${p.name}=${value(op, p.name)}`).join('&')}` : '' }
const good = (op) => Object.entries(op.responses).find(([code]) => code < 400)
const answers = (op) => see(good(op)?.[1])?.content?.['application/json']

function code(all) {
  const pre = $('pre', { tabIndex: 0 })
  const tabs = Object.keys(all).map((name) => $('button', { type: 'button', role: 'tab', onclick: () => show(name) }, name))
  const copy = $('button', { type: 'button', className: 'copy', onclick: async () => { await navigator.clipboard.writeText(pre.textContent); copy.textContent = 'Скопійовано'; setTimeout(() => (copy.textContent = 'Копіювати'), 1500) } }, 'Копіювати')
  function show(name) {
    for (const t of tabs) t.setAttribute('aria-selected', t.textContent === name)
    pre.textContent = all[name]
    pre.setAttribute('aria-label', name)
  }
  show(tabs[0].textContent)
  return $('div', { className: 'code' }, $('div', { className: 'tabs' }, $('span', { role: 'tablist', 'aria-label': 'Приклад' }, ...tabs), copy), pre)
}

/** Where the numbers that the server gives are needed again: a new order is at once in the field of the request that cancels it. */
const places = []
const give = (op, got) => {
  for (const [to, field] of Object.entries(op['x-gives'] ?? {}))
    for (const p of places) if (p.path.startsWith(to) && to.endsWith(`{${p.name}}`) && got?.[field] !== undefined) p.input.value = got[field]
}

/** Sends a real request, when the page is opened from a running server. */
function attempt(verb, path, op) {
  if (!alive || op['x-stream']) return null
  const inputs = params(op).map((p) => [p, $('input', { value: p.example ?? (p.required ? example(p.schema) : '') })])
  for (const [p, input] of inputs) if (p.in === 'path') places.push({ path, name: p.name, input })
  const body = see(op.requestBody)?.content?.['application/json']
  const text = body && $('textarea', { rows: 6, 'aria-label': 'Тіло запиту', value: JSON.stringify(body.example ?? example(body.schema), null, 2) })
  const out = $('div', { className: 'answer', role: 'status' })
  const go = $('button', { className: 'go' }, 'Надіслати')
  async function send(e) {
    e.preventDefault()
    const url = new URL(path.replace(/\{(\w+)\}/g, (_, n) => encodeURIComponent(inputs.find(([p]) => p.name === n)[1].value)), location.origin)
    for (const [p, i] of inputs) if (p.in === 'query' && i.value) url.searchParams.set(p.name, i.value)
    go.disabled = true
    const from = performance.now()
    try {
      const r = await fetch(url, { method: verb.toUpperCase(), headers: { ...Object.fromEntries(inputs.filter(([p, i]) => p.in === 'header' && i.value).map(([p, i]) => [p.name, i.value])), ...(key && op.security?.some((s) => 'key' in s) ? { Authorization: `Bearer ${key}` } : {}), ...(text ? { 'Content-Type': 'application/json' } : {}) }, body: text?.value })
      const got = await r.text()
      let shown = got
      try {
        const read = JSON.parse(got)
        shown = JSON.stringify(read, null, 2)
        if (r.ok) give(op, read)
      } catch { /* not JSON */ }
      out.replaceChildren($('p', { className: r.ok ? 'ok' : 'bad' }, `${r.status} ${r.statusText}, ${Math.round(performance.now() - from)} мс`), ...(shown ? [$('div', { className: 'code' }, $('pre', { tabIndex: 0, 'aria-label': 'Відповідь' }, shown.slice(0, 20000)))] : []))
    } catch (e) {
      out.replaceChildren($('p', { className: 'bad' }, `Сервер не відповів: ${e.message}`))
    }
    go.disabled = false
  }
  return $('details', {}, $('summary', {}, 'Спробувати'), $('form', { onsubmit: send, style: 'margin-top: 12px' }, ...inputs.map(([p, i]) => $('label', {}, `${p.name}${p.required ? '' : ' (не обов’язково)'}`, i)), text ?? null, go, out))
}

function card(verb, path, op) {
  const body = see(op.requestBody)?.content?.['application/json']
  const back = answers(op)
  const wrong = Object.entries(op.responses).filter(([c]) => c >= 400)
  return $('article', { id: op.operationId },
    $('h3', {}, op.summary),
    $('p', { className: 'path' }, $('span', { className: `verb ${verb}` }, op['x-stream'] ? (good(op)[0] === '101' ? 'WS' : 'SSE') : verb.toUpperCase()), path),
    op.description ? $('p', { className: 'lead', style: 'margin: 0' }, op.description) : null,
    op.security?.length ? $('p', { className: 'soft' }, op.security.map((s) => doc.components.securitySchemes[Object.keys(s)[0]].description).join(' ')) : null,
    params(op).length ? table(params(op).map((p) => [p.name, `${kind(see(p.schema))}${p.required ? '' : ', не обов’язково'}`, p.description ?? ''])) : null,
    body ? $('details', {}, $('summary', {}, 'Поля запиту'), table(fields(body.schema))) : null,
    op['x-stream'] ? code(op['x-stream']) : code(op['x-samples'] ?? samples(verb, path, op)),
    ...Object.entries(op.responses).filter(([c]) => c < 400).map(([c, r]) => $('p', {}, $('b', {}, c), ` ${see(r).description}`)),
    back ? code({ Відповідь: JSON.stringify(back.example ?? example(back.schema), null, 2) }) : null,
    back && fields(back.schema).length ? $('details', {}, $('summary', {}, 'Поля відповіді'), table(fields(back.schema))) : null,
    ...(op['x-messages'] ?? []).map((m) => $('details', {}, $('summary', {}, $('code', {}, m.name), ` ${m.description}`), code({ [m.from === 'client' ? 'Ви надсилаєте' : 'Надсилає сервер']: JSON.stringify(m.example ?? example(m.schema), null, 2) }), table(fields(m.schema)))),
    wrong.length ? $('details', {}, $('summary', {}, 'Помилки'), table(wrong.map(([c, r]) => [c, '', see(r).description]))) : null,
    attempt(verb, path, op))
}

/** A key for trying, made by the same requests that are described below. */
function keys() {
  const how = doc['x-key']
  if (!how) return null
  const field = $('input', { value: key, autocomplete: 'off', spellcheck: false, oninput: () => (key = field.value.trim()) })
  const note = $('p', { role: 'status', className: 'soft' }, alive ? how.text : `${how.text} Тут лише опис: щоб надсилати запити, запустіть проєкт у себе.`)
  const get = $('button', { type: 'button', className: 'go', onclick: async () => {
    try {
      for (const step of how.steps) {
        const r = await fetch(step.path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(step.body ?? {}) })
        if (!r.ok) throw new Error(`${r.status}`)
        if (step.take) key = field.value = (await r.json())[step.take]
      }
      note.textContent = 'Ключ готовий. Далі «Спробувати» надсилає його сам.'
    } catch (e) {
      note.textContent = `Не вдалося отримати ключ: ${e.message}`
    }
  } }, 'Отримати ключ для спроб')
  return $('div', { className: 'key' }, note, ...(alive ? [$('label', {}, 'Ключ', field), get] : []))
}

const all = Object.entries(doc.paths).flatMap(([path, verbs]) => Object.entries(verbs).map(([verb, op]) => ({ path, verb, op })))
document.title = doc.info.title
document.documentElement.style.setProperty('--accent', doc['x-accent'] ?? '')
document.querySelector('nav').append($('a', { href: '../' }, '← До сайту'), ...doc.tags.flatMap((t) => [$('b', {}, t.name), $('ul', {}, ...all.filter(({ op }) => op.tags[0] === t.name).map(({ op }) => $('li', {}, $('a', { href: `#${op.operationId}` }, op.summary))))]))
document.querySelector('main').replaceChildren(
  $('h1', {}, doc.info.title),
  $('p', { className: 'lead' }, doc.info.description),
  $('p', {}, 'Адреса: ', $('code', {}, base), '. Опис для програм: ', $('a', { href: 'openapi.json' }, 'openapi.json'), ' (OpenAPI 3.1). З нього можна згенерувати клієнт будь-якою мовою.'),
  ...[keys()].filter(Boolean),
  ...doc.tags.flatMap((t) => [$('h2', {}, t.name), t.description ? $('p', { className: 'lead' }, t.description) : '', ...all.filter(({ op }) => op.tags[0] === t.name).map(({ path, verb, op }) => card(verb, path, op))]))
if (location.hash) document.getElementById(location.hash.slice(1))?.scrollIntoView()
const links = [...document.querySelectorAll('nav li a')]
const watch = new IntersectionObserver((seen) => {
  for (const s of seen) if (s.isIntersecting) for (const a of links) a.toggleAttribute('aria-current', a.hash === `#${s.target.id}`)
}, { rootMargin: '-10% 0px -80%' })
document.querySelectorAll('article').forEach((a) => watch.observe(a))
