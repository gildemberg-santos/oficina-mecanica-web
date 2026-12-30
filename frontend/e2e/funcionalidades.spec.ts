import { type Browser, expect, type Page, test } from '@playwright/test'

const adminEmail = process.env.E2E_EMAIL ?? 'e2e@example.com'
const password = process.env.E2E_PASSWORD ?? 'senha-e2e-123'
const run = String(Date.now())
const company = `Chaves ${run}`

async function login(page: Page, user: string, heading: string) {
  await page.goto('/login')
  await page.getByLabel('E-mail').fill(user)
  await page.getByLabel('Senha').fill(password)
  await page.getByRole('button', { name: 'Entrar' }).click()
  await expect(page.getByRole('heading', { name: heading })).toBeVisible()
}

async function add(page: Page, path: string, button: string, fields: Record<string, string>) {
  await page.goto(path)
  await page.getByRole('button', { name: button }).click()
  const dialog = page.getByRole('dialog')
  for (const [name, value] of Object.entries(fields)) {
    const field = dialog.locator(`[name="${name}"]`)
    if ((await field.evaluate((e) => e.tagName)) === 'SELECT') await field.selectOption({ label: value })
    else await field.fill(value)
  }
  await dialog.getByRole('button', { name: 'Salvar' }).click()
  await expect(dialog).toBeHidden()
}

/** O administrador escolhe a situação de cada funcionalidade na linha da empresa. */
async function switchFeatures(browser: Browser, company: string, choices: Record<string, string>) {
  const page = await (await browser.newContext()).newPage()
  await login(page, adminEmail, 'Empresas')
  await page.getByRole('button', { name: `Funcionalidades de ${company}` }).click()
  const dialog = page.getByRole('dialog')
  for (const [name, choice] of Object.entries(choices)) await dialog.getByLabel(name).selectOption({ label: choice })
  await dialog.getByRole('button', { name: 'Salvar' }).click()
  await expect(dialog).toBeHidden()
  await page.context().close()
}

test('o administrador desliga funcionalidades de uma empresa e religa', async ({ page, browser }) => {
  await login(page, adminEmail, 'Empresas')
  await add(page, '/companies', 'Adicionar empresa', {
    name: company,
    ownerName: 'Dono',
    ownerEmail: `chaves-${run}@example.com`,
    ownerPassword: password,
  })
  await page.getByRole('button', { name: 'Sair' }).click()
  await expect(page.getByLabel('E-mail')).toBeVisible()
  await login(page, `chaves-${run}@example.com`, 'Dashboard')
  await add(page, '/clients', 'Adicionar cliente', { name: 'Ana', whatsapp: '(85) 99999-0000' })
  await add(page, '/services', 'Adicionar serviço', { description: 'Lavagem', priceCents: '50,00' })
  await page.goto('/work-orders/new')
  await page.locator('[name="clientId"]').selectOption({ label: 'Ana' })
  await page.getByRole('combobox', { name: 'Adicionar peça ou serviço' }).fill('lavagem')
  await page.getByRole('option', { name: /Lavagem/ }).click()
  await page.locator('[name="type"]').selectOption('orcamento')
  await page.getByRole('button', { name: 'Salvar OS' }).click()

  const whatsapp = page.getByRole('button', { name: 'Enviar por WhatsApp' })
  const approval = page.getByRole('heading', { name: 'Aprovação pelo cliente' })
  const inspection = page.getByRole('button', { name: 'Preencher vistoria' })
  for (const item of [whatsapp, approval, inspection]) await expect(item).toBeVisible()

  const optional = ['Mensagens por WhatsApp', 'Aprovação por link', 'Vistoria de entrada', 'Contas a receber']
  const all = (choice: string) => Object.fromEntries(optional.map((name) => [name, choice]))
  await switchFeatures(browser, company, all('Desligada'))
  await page.reload()
  await expect(page.getByRole('button', { name: 'Imprimir' })).toBeVisible()
  for (const item of [whatsapp, approval, inspection]) await expect(item).toHaveCount(0)
  await expect(page.getByRole('link', { name: 'Contas a receber' })).toHaveCount(0)

  await switchFeatures(browser, company, all('Seguir a geral (ligada)'))
  await page.reload()
  for (const item of [whatsapp, approval, inspection]) await expect(item).toBeVisible()
})
