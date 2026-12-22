import { expect, test, type Page } from '@playwright/test'
import { randomUUID } from 'node:crypto'

test('desktop and mobile exchange messages, recover after disconnect and respect room selection', async ({
  browser,
  page,
}, testInfo) => {
  const phone = await browser.newPage({
    viewport: { width: 390, height: 844 },
    baseURL: 'http://127.0.0.1:8080',
  })
  async function login(target: Page, name: string) {
    await target.goto('/')
    await target.getByLabel('Seu nome').fill(name)
    await target.getByRole('button', { name: 'Entrar' }).click()
    await expect(target.getByText('Conectado', { exact: true })).toBeVisible()
  }
  const message = randomUUID()
  await page.goto('/')
  await expect(page.getByLabel('Seu nome')).toBeVisible()
  await page.screenshot({ path: testInfo.outputPath('welcome.png') })
  await login(page, 'Rafa')
  await login(phone, 'Dani')
  await page.getByLabel('Mensagem', { exact: true }).fill(message)
  await page.getByLabel('Mensagem', { exact: true }).press('Enter')
  await expect(phone.getByText(message, { exact: true })).toBeVisible()
  await page.screenshot({ path: testInfo.outputPath('desktop.png') })
  await phone.screenshot({ path: testInfo.outputPath('mobile.png') })
  await phone.context().setOffline(true)
  await page.getByLabel('Mensagem', { exact: true }).fill('Retorno ' + message)
  await page.getByRole('button', { name: 'Enviar' }).click()
  await expect(
    page.getByText('Retorno ' + message, { exact: true }),
  ).toBeVisible()
  await phone.context().setOffline(false)
  await expect(
    phone.getByText('Retorno ' + message, { exact: true }),
  ).toHaveCount(1)
  await phone.getByLabel('Abrir canais').click()
  await phone.getByRole('button', { name: 'ideias' }).click()
  await expect(phone.getByRole('heading', { name: 'ideias' })).toBeVisible()
  await expect(phone.getByText(message, { exact: true })).toHaveCount(0)
  await phone.getByLabel('Mensagem', { exact: true }).fill('Ideia ' + message)
  await phone.getByRole('button', { name: 'Enviar' }).click()
  await expect(
    phone.getByText('Ideia ' + message, { exact: true }),
  ).toBeVisible()
  await expect(page.getByText('Ideia ' + message, { exact: true })).toHaveCount(
    0,
  )
  await page.reload()
  await expect(page.getByText(message, { exact: true })).toHaveCount(1)
  await page.getByLabel('Sair').click()
  await expect(page.getByLabel('Seu nome')).toBeVisible()
  await phone.close()
})
