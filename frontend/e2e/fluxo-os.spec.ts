import { expect, test, type Page } from '@playwright/test'

const email = process.env.E2E_EMAIL ?? 'e2e@example.com'
const password = process.env.E2E_PASSWORD ?? 'senha-e2e-123'
const run = String(Date.now())
const ownerEmail = `dono-${run}@example.com`

async function login(page: Page, user: string, heading: string, pass = password) {
  await page.goto('/login')
  await page.getByLabel('E-mail').fill(user)
  await page.getByLabel('Senha').fill(pass)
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

async function closeCash(page: Page, counted: string) {
  await page.getByRole('button', { name: 'Fechar caixa' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.locator('[name="countedCashCents"]').fill(counted)
  await dialog.getByRole('button', { name: 'Fechar caixa' }).click()
  await expect(dialog).toBeHidden()
}

test('login, cadastros, OS até a entrega, caixa e estoque', async ({ page }) => {
  // O administrador da plataforma cadastra a empresa; o dono dela faz o restante.
  await login(page, email, 'Empresas')
  await add(page, '/companies', 'Adicionar empresa', {
    name: `Oficina ${run}`,
    ownerName: 'Dono',
    ownerEmail,
    ownerPassword: password,
  })
  await page.getByRole('button', { name: 'Sair' }).click()
  await expect(page.getByLabel('E-mail')).toBeVisible()
  await login(page, ownerEmail, 'Dashboard')

  // Um JPEG gerado na página faz as vezes da logo enviada pelo dono.
  await page.goto('/settings')
  const jpeg = await page.evaluate(() => {
    const canvas = document.createElement('canvas')
    canvas.width = 1200
    canvas.height = 400
    canvas.getContext('2d')!.fillRect(0, 0, 1200, 400)
    return canvas.toDataURL('image/jpeg').split(',')[1]
  })
  await page
    .getByLabel('Arquivo da logo')
    .setInputFiles({ name: 'logo.jpg', mimeType: 'image/jpeg', buffer: Buffer.from(jpeg, 'base64') })
  await expect(page.getByRole('img', { name: 'Logo da empresa' })).toHaveJSProperty('naturalWidth', 600)

  const client = `Cliente ${run}`
  await add(page, '/clients', 'Adicionar cliente', { name: client, whatsapp: '(85) 99999-0000' })
  await add(page, '/vehicles', 'Adicionar veículo', { clientId: client, plate: 'abc1d23', model: 'Gol' })
  await add(page, '/product-groups', 'Adicionar grupo', { name: 'Filtros', prefix: 'fil' })
  await add(page, '/product-groups', 'Adicionar grupo', {
    name: 'Óleo',
    parentId: 'Filtros (FIL)',
    prefix: 'ole',
  })
  await add(page, '/products', 'Adicionar peça', {
    description: `Filtro ${run}`,
    groupId: 'Filtros › Óleo (FIL-OLE)',
    salePriceCents: '35,00',
    stockQty: '10',
  })

  await add(page, '/services', 'Adicionar serviço', { description: `Lavagem ${run}`, priceCents: '50,00' })

  await page.goto('/cash')
  await page
    .getByRole('button', { name: 'Abrir caixa' })
    .or(page.getByRole('button', { name: 'Novo movimento' }))
    .waitFor()
  if (await page.getByRole('button', { name: 'Fechar caixa' }).isVisible()) await closeCash(page, '0')
  await page.locator('[name="opening"]').fill('100,00')
  await page.getByRole('button', { name: 'Abrir caixa' }).click()
  await expect(page.getByTestId('balance')).toContainText('100,00')

  await page.goto('/work-orders/new')
  await page.locator('[name="clientId"]').selectOption({ label: client })
  await page.locator('[name="vehicleId"]').selectOption({ index: 1 })
  // A peça pelo código interno, só com o teclado; o serviço pelo nome.
  const search = page.getByRole('combobox', { name: 'Adicionar peça ou serviço' })
  await search.fill('fil-ole-0001')
  await search.press('Enter')
  await expect(page.getByText('(Peça · FIL-OLE-0001)')).toBeVisible()
  await search.fill('lavagem')
  await page.getByRole('option', { name: new RegExp(`Lavagem ${run}`) }).click()
  await page.locator('[name="type"]').selectOption('orcamento')
  await expect(page.locator('[name="validUntil"]')).not.toHaveValue('')
  await page.getByRole('button', { name: 'Salvar OS' }).click()

  // O orçamento abre no WhatsApp com a mensagem pronta; o site externo é substituído.
  await page.context().route('https://wa.me/**', (route) => route.fulfill({ body: 'WhatsApp' }))
  await page.getByRole('button', { name: 'Enviar por WhatsApp' }).click()
  const popup = page.waitForEvent('popup')
  await page.getByRole('dialog').getByRole('link', { name: 'Abrir WhatsApp' }).click()
  const whatsapp = await popup
  await whatsapp.waitForURL(/wa\.me\/5585999990000/)
  expect(new URL(whatsapp.url()).searchParams.get('text')).toContain('*Total: R$ 85,00*')
  expect(new URL(whatsapp.url()).searchParams.get('text')).toMatch(/\/orcamento#[0-9a-f]{64}$/)
  await whatsapp.close()
  await expect(page.getByText('orçamento aberto para envio em')).toBeVisible()

  // Vistoria de entrada antes da resposta: não muda a versão do orçamento que será aprovada.
  await page.getByRole('button', { name: 'Preencher vistoria' }).click()
  const inspection = page.getByRole('dialog')
  await inspection.getByLabel('Combustível').selectOption('meio')
  await inspection.getByRole('group', { name: 'Lataria e pintura' }).getByLabel('Avaria').check()
  await inspection.getByLabel('Observação: Lataria e pintura').fill('risco na porta')
  await inspection.getByRole('button', { name: 'Salvar vistoria' }).click()
  await expect(inspection).toBeHidden()
  await expect(page.getByText('Lataria e pintura (risco na porta)')).toBeVisible()
  await page.getByLabel('Foto de').selectOption('lataria')
  const picture = { name: 'foto.jpg', mimeType: 'image/jpeg', buffer: Buffer.from(jpeg, 'base64') }
  await page.getByLabel('Arquivos das fotos').setInputFiles([picture, picture])
  await expect(page.getByText('2 de 12 fotos')).toBeVisible()
  await page.getByRole('button', { name: 'Ampliar foto 1: Lataria e pintura' }).click()
  await expect(page.getByRole('img', { name: 'Lataria e pintura' })).toHaveJSProperty('naturalWidth', 1200)
  await page.getByRole('button', { name: 'Remover foto' }).click()
  await page.getByRole('button', { name: 'Confirmar' }).click()
  await expect(page.getByText('1 de 12 fotos')).toBeVisible()

  // Orçamento: o cliente aprova só a peça e a mesma OS segue como serviço.
  await expect(page.getByRole('button', { name: 'Iniciar serviço' })).toHaveCount(0)
  await page.getByRole('checkbox', { name: `Lavagem ${run}` }).uncheck()
  await expect(page.getByTestId('approved-total')).toContainText('35,00')
  await page.getByLabel('Como o cliente respondeu').fill('por telefone')
  await page.getByRole('button', { name: 'Aprovar orçamento' }).click()
  await expect(page.getByText('Itens recusados pelo cliente')).toBeVisible()

  await page.getByRole('button', { name: 'Registrar sinal' }).click()
  const deposit = page.getByRole('dialog')
  await deposit.locator('[name="amountCents"]').fill('5,00')
  await deposit.getByRole('button', { name: 'Registrar' }).click()
  await expect(page.getByTestId('order-balance')).toContainText('30,00')

  for (const action of ['Iniciar serviço', 'Finalizar serviço', 'Entregar veículo']) {
    await page.getByRole('button', { name: action }).click()
  }
  // R$ 10,00 agora e o restante em duas parcelas.
  const delivery = page.getByRole('dialog')
  await delivery.getByLabel('Valor (R$)').fill('10,00')
  await delivery.getByLabel('Parcelas').fill('2')
  await delivery.getByRole('button', { name: 'Confirmar entrega' }).click()
  await expect(delivery).toBeHidden()
  // O status aparece de novo, oculto, para a impressão.
  await expect(page.getByRole('article').getByText('Entregue', { exact: true }).filter({ visible: true })).toHaveCount(
    1,
  )

  // A logo só aparece na impressão.
  const logo = page.getByAltText('Logo da empresa')
  await expect(logo).toBeHidden()
  await page.emulateMedia({ media: 'print' })
  await expect(logo).toBeVisible()
  await expect(page.getByText(/Ordem de Serviço nº \d+/)).toBeVisible()
  await expect(page.getByText('Desenvolvido por NextCore · nextcore.dev.br')).toBeVisible()
  await expect(logo).toHaveJSProperty('naturalWidth', 600)
  await page.emulateMedia({ media: null })

  await page.goto('/receivables')
  for (const left of [1, 0]) {
    await page.getByRole('button', { name: 'Receber' }).first().click()
    await page.getByRole('dialog').getByRole('button', { name: 'Receber' }).click()
    await expect(page.getByRole('dialog')).toBeHidden()
    await expect(page.getByRole('button', { name: 'Receber' })).toHaveCount(left)
  }

  await page.goto('/cash')
  await expect(page.getByTestId('balance')).toContainText('135,00')
  await page.goto('/products')
  await expect(page.getByRole('row', { name: new RegExp(`Filtro ${run}`) })).toContainText('9')
  // A edição da peça não mostra nem altera o estoque.
  await page.getByRole('button', { name: 'Editar' }).click()
  const editDialog = page.getByRole('dialog')
  await expect(editDialog.locator('[name="stockQty"]')).toHaveCount(0)
  await editDialog.locator('[name="salePriceCents"]').fill('40,00')
  await editDialog.getByRole('button', { name: 'Salvar' }).click()
  await expect(editDialog).toBeHidden()
  await expect(page.getByRole('row', { name: new RegExp(`Filtro ${run}`) })).toContainText('40,00')
  await expect(page.getByRole('row', { name: new RegExp(`Filtro ${run}`) })).toContainText('9')

  await page.goto('/cash')
  await expect(page.getByTestId('drawer')).toContainText('135,00')
  await closeCash(page, '130,00')
  await expect(page.getByRole('button', { name: 'Abrir caixa' })).toBeVisible()
  await page.getByRole('tab', { name: 'Histórico' }).click()
  await expect(page.getByRole('cell', { name: '-R$\u00a05,00' })).toBeVisible()

  // Outro orçamento, respondido pelo próprio cliente: sem login, no celular e só com o link.
  await page.goto('/work-orders/new')
  await page.locator('[name="clientId"]').selectOption({ label: client })
  for (const text of [`Filtro ${run}`, `Lavagem ${run}`]) {
    await page.getByRole('combobox', { name: 'Adicionar peça ou serviço' }).fill(text)
    await page.getByRole('option', { name: new RegExp(text) }).click()
  }
  await page.locator('[name="type"]').selectOption('orcamento')
  await page.getByRole('button', { name: 'Salvar OS' }).click()
  await page.getByRole('button', { name: 'Gerar link' }).click()
  const approvalUrl = await page.getByLabel('Link para enviar').inputValue()
  const visitor = await page
    .context()
    .browser()!
    .newContext({ viewport: { width: 360, height: 740 } })
  const phone = await visitor.newPage()
  await phone.goto(approvalUrl)
  await expect(phone.getByTestId('public-total')).toContainText('90,00')
  expect(await phone.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360)
  await phone.getByRole('checkbox', { name: `Lavagem ${run}` }).uncheck()
  await phone.getByRole('button', { name: 'Aprovar itens marcados' }).click()
  await phone.getByRole('button', { name: 'Confirmar' }).click()
  await expect(phone.getByText('Orçamento aprovado em parte')).toBeVisible()
  await phone.reload()
  await expect(phone.getByText('Orçamento aprovado em parte')).toBeVisible()
  await visitor.close()
  await page.reload()
  await expect(page.getByText('pelo cliente no link')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Iniciar serviço' })).toBeVisible()

  // No celular nada fica cortado na lateral e a navegação passa para a barra inferior.
  const desktop = page.viewportSize()!
  await page.setViewportSize({ width: 360, height: 740 })
  for (const path of ['/dashboard', '/work-orders', '/products', '/cash', '/receivables', '/settings']) {
    await page.goto(path)
    await page.waitForLoadState('networkidle')
    expect(await page.evaluate(() => document.documentElement.scrollWidth), path).toBeLessThanOrEqual(360)
  }
  await page.goto('/products')
  await expect(page.getByRole('button', { name: 'Movimentar' })).toBeInViewport()
  await page.getByRole('button', { name: 'Menu' }).click()
  await page.getByRole('dialog', { name: 'Menu' }).getByRole('link', { name: 'Clientes' }).click()
  await expect(page.getByRole('heading', { name: 'Clientes' })).toBeVisible()
  await page.setViewportSize(desktop)

  const newPassword = `${password}-nova`
  await page.goto('/settings')
  await page.getByRole('button', { name: 'Alterar minha senha' }).click()
  const passwordDialog = page.getByRole('dialog')
  await passwordDialog.locator('[name="currentPassword"]').fill(password)
  await passwordDialog.locator('[name="newPassword"]').fill(newPassword)
  await passwordDialog.locator('[name="confirmation"]').fill(newPassword)
  await passwordDialog.getByRole('button', { name: 'Salvar' }).click()
  await expect(passwordDialog).toBeHidden()
  await page.getByRole('button', { name: 'Sair' }).click()
  await expect(page.getByLabel('E-mail')).toBeVisible()
  await login(page, ownerEmail, 'Dashboard', newPassword)
})
