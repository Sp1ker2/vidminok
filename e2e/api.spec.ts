import { expect, test, type APIResponse } from '@playwright/test'
import Ajv from 'ajv/dist/2020.js'
import { readFileSync } from 'node:fs'

const doc = JSON.parse(readFileSync('../web/public/docs/openapi.json', 'utf8'))
const ajv = new Ajv({ strict: false, validateFormats: false })
ajv.addSchema(doc, 'api')

/** What the server says must be what the documentation promises. */
async function fits(r: APIResponse, path: string, verb = 'get') {
  const code = String(r.status())
  expect(Object.keys(doc.paths[path][verb].responses), `${verb} ${path} ${await r.text()}`).toContain(code)
  const at = doc.paths[path][verb].responses[code].$ref ?? `#/paths/${path.replaceAll('/', '~1')}/${verb}/responses/${code}`
  const ok = ajv.validate({ $ref: `api${at}/content/application~1json/schema` }, await r.json())
  expect(ok, `${path} ${code}: ${ajv.errorsText()}`).toBe(true)
}
let n = 0
const headers = () => ({ 'X-Test-Address': `203.0.113.${++n}` })

test('every example of the documentation works and gets what is described', async ({ request }) => {
  for (const [path, verbs] of Object.entries(doc.paths) as [string, Record<string, any>][])
    for (const [verb, op] of Object.entries(verbs)) {
      const params = Object.fromEntries((op.parameters ?? []).filter((p: any) => p.example !== undefined).map((p: any) => [p.name, p.example]))
      const media = op.requestBody?.content['application/json']
      const r = await request.fetch(path, { method: verb, params, headers: headers(), ...(media ? { data: media.example } : {}) })
      expect(r.ok(), path).toBe(true)
      await fits(r, path, verb)
      const promised = Object.values(op.responses as Record<string, any>)[0].content['application/json'].schema.properties?.text?.example
      if (promised) expect((await r.json()).text, path).toBe(promised)
    }
})

test('mistakes look as described', async ({ request }) => {
  const get = (path: string, params = {}, more = {}) => request.get(path, { params, headers: { ...headers(), ...more } })
  await fits(await get('/v1/name', { full: 'Саша' }), '/v1/name')
  await fits(await get('/v1/money', { amount: '1e9' }), '/v1/money')
  await fits(await get('/v1/count', { n: 1 }), '/v1/count')
  await fits(await get('/v1/number', { n: 1 }, { Authorization: 'Bearer vid_wrong' }), '/v1/number')
  await fits(await request.post('/v1/names', { data: 'не JSON', headers: headers() }), '/v1/names', 'post')
  await fits(await request.post('/v1/names', { data: { names: Array(101).fill({ full: 'Іван' }) }, headers: headers() }), '/v1/names', 'post')
})

test('the page of the documentation gets a key and tries a request', async ({ page }) => {
  await page.setExtraHTTPHeaders({ 'X-Test-Address': '198.51.100.7' })
  await page.goto('/docs/')
  await page.getByRole('button', { name: 'Отримати ключ для спроб' }).click()
  await expect(page.getByText('Ключ готовий')).toBeVisible()
  const name = page.locator('#name')
  await name.getByText('Спробувати').click()
  await name.getByRole('button', { name: 'Надіслати' }).click()
  await expect(name.locator('.answer .ok')).toHaveText(/^200 /)
  await expect(name.getByLabel('Відповідь').last()).toContainText('Шановна Маріє')
})
