// Pictures of all the sizes, to look at with your own eyes: node look.mjs folder [address]
import { chromium } from '@playwright/test'
const [, , to, at = 'http://localhost:8250/'] = process.argv
const browser = await chromium.launch({ channel: process.env.CHANNEL, args: ['--mute-audio'] })
await Promise.all([[1440, 900, 'light'], [1440, 900, 'dark'], [768, 1024, 'light'], [360, 740, 'dark']].map(async ([width, height, colorScheme]) => {
  const page = await browser.newPage({ viewport: { width, height }, colorScheme, reducedMotion: 'reduce' })
  await page.goto(at)
  await page.waitForTimeout(1500)
  await page.screenshot({ path: `${to}/${width}-${colorScheme}.png`, fullPage: true })
}))
await browser.close()
