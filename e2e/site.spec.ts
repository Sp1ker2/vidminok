import { expect, test, type Page } from '@playwright/test'
import { readFileSync } from 'node:fs'

const axe = readFileSync('node_modules/axe-core/axe.min.js', 'utf8')

const open = async (page: Page) => {
  const wrong: string[] = []
  page.on('console', (m) => { if (m.type() === 'error') wrong.push(m.text()) })
  page.on('pageerror', (e) => wrong.push(e.message))
  await page.goto('/')
  await expect(page.getByRole('row').nth(5)).toBeVisible() // the engine has come
  return wrong
}

test('a name goes through all the cases', async ({ page }) => {
  const asked: string[] = []
  page.on('request', (r) => asked.push(r.url()))
  const wrong = await open(page)
  const name = page.getByLabel('Ваше ім’я, прізвище чи по батькові')
  await name.fill('Кравець Сидір Петрович')
  await expect(page.getByText('Звертання в листі: Шановний Сидоре Петровичу!')).toBeVisible()
  await page.getByRole('button', { name: /^Орудний/ }).click()
  await expect(page.locator('.big')).toHaveText('Пишаюся Кравцем Сидором Петровичем')
  await name.fill('Саша Мельник')
  await page.getByRole('button', { name: 'Жінка' }).click()
  await expect(page.locator('.big')).toHaveText('Пишаюся Мельник Сашею')
  await name.fill('<img src=x onerror=alert(1)>')
  await expect(page.locator('#problem')).toHaveText(/українськими літерами/)
  expect(asked.filter((u) => u.includes('/v1/'))).toEqual([]) // names stay in the browser
  expect(wrong).toEqual([])
})

test('numbers and money', async ({ page }) => {
  await open(page)
  await page.getByRole('button', { name: 'людина' }).click()
  await page.getByRole('slider').fill('21')
  await expect(page.locator('.sum')).toHaveText('21 людина')
  await page.getByRole('button', { name: 'Більше' }).click()
  await expect(page.locator('.sum')).toHaveText('22 людини')
  await page.getByLabel('До сплати').fill('21 002,2')
  await expect(page.locator('#words')).toHaveText('Двадцять одна тисяча дві гривні 20 копійок')
  await page.getByRole('button', { name: 'долар' }).click()
  await expect(page.locator('#words')).toHaveText('Двадцять одна тисяча два долари США 20 центів')
  await page.getByLabel('До сплати').fill('багато')
  await expect(page.locator('#words')).toHaveText(/Сума має бути числом/)
})

test('a list becomes a table to save', async ({ page }) => {
  await open(page)
  await page.getByLabel('Імена, кожне з нового рядка').fill('Ольга Заярна\n\nJohn')
  await expect(page.getByRole('row')).toHaveCount(3)
  await expect(page.getByRole('row').nth(1)).toHaveText('Шановна ОльгоЗаярній Ользі')
  const file = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Завантажити таблицю' }).click()
  expect((await file).suggestedFilename()).toBe('звертання.csv')
})

test('without the rules the page says so and tries again', async ({ page }) => {
  let broken = true
  await page.route('**/engine*.gz', (r) => (broken ? r.abort() : r.continue()))
  await page.goto('/')
  await expect(page.getByText('Не вдалося завантажити правила')).toBeVisible()
  broken = false
  await page.getByRole('button', { name: 'Спробувати ще раз' }).click()
  await expect(page.getByText('Звертання в листі: Шановна Маріє!')).toBeVisible()
})

for (const colorScheme of ['light', 'dark'] as const)
  for (const width of [320, 390, 768, 1024, 1920])
    test(`fits ${width} wide, ${colorScheme}, and everyone can read it`, async ({ page }) => {
      await page.setViewportSize({ width, height: 800 })
      await page.emulateMedia({ colorScheme, reducedMotion: 'reduce' })
      for (const at of ['/', '/docs/']) {
        await page.goto(at)
        if (at === '/') {
          await expect(page.getByRole('row').nth(5)).toBeVisible()
          await page.getByLabel('Ваше ім’я, прізвище чи по батькові').fill('Нечуй-Левицький Пантелеймон Святославович')
          await page.getByRole('slider').fill('125')
        } else await expect(page.getByRole('heading', { level: 1 })).toHaveText('API Відмінок')
        expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth), at).toBeLessThanOrEqual(0)
        expect(await page.evaluate(() => [...document.querySelectorAll('.sum, .big, h1, h2, button')].filter((e) => e.scrollWidth > e.clientWidth + 1).map((e) => e.textContent)), at).toEqual([])
        await page.evaluate(axe) // a tag with a script would be stopped by our own policy
        const bad = await page.evaluate(async () => {
          const { axe } = window as unknown as { axe: { run(o: object): Promise<{ violations: { id: string; nodes: { html: string }[] }[] }> } }
          return (await axe.run({ resultTypes: ['violations'] })).violations.map((v) => `${v.id}: ${v.nodes[0]!.html.slice(0, 120)}`)
        })
        expect(bad, at).toEqual([])
      }
    })

test('the theme is remembered', async ({ page }) => {
  await page.emulateMedia({ colorScheme: 'light' })
  await page.goto('/')
  await page.getByRole('button', { name: 'Темна тема' }).click()
  await page.reload()
  await expect(page.getByRole('button', { name: 'Світла тема' })).toBeVisible()
})
