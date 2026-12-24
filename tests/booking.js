// Playwright CLI run-code. Use an isolated local instance with the demo webhook.
async page => {
  const { origin, hostname } = new URL(page.url())
  if (!['localhost', '127.0.0.1'].includes(hostname)) throw new Error('Use a local demo')
  const browser = page.context().browser()
  const owner = await browser.newPage({ viewport: { width: 390, height: 844 } })
  const client = await browser.newPage({ viewport: { width: 375, height: 812 } })
  const button = (p, name) => p.getByRole('button', { name, exact: true })
  const number = String(Date.now()).slice(-8)

  async function identify(p, first, last, phone, action) {
    await p.getByLabel('Имя', { exact: true }).fill(first)
    await p.getByLabel('Фамилия').fill(last)
    await p.getByLabel('Телефон').fill(phone)
    await button(p, 'Продолжить').click()
    await p.getByLabel('Код подтверждения').fill('0000')
    await button(p, action).click()
  }

  try {
    await owner.goto(origin)
    await identify(owner, 'Анна', 'Соколова', '+700' + number, 'Создать календарь')
    await button(owner, 'Опубликовать расписание').click()
    await button(owner, 'Скопировать ссылку').waitFor()
    if (await owner.evaluate(() => window.scrollY > 0)) throw new Error('Link is outside the viewport')
    const url = await owner.getByRole('link', { name: 'Открыть' }).getAttribute('href')
    await client.goto(url)
    const hours = client.getByRole('region', { name: 'Свободное время' })
    const slot = hours.getByRole('button').first()
    const time = await slot.innerText()
    await slot.click()
    await identify(client, 'Михаил', 'Орлов', '+701' + number, 'Подтвердить запись')
    // After confirmation there must be no second "Book" click.
    await client.getByRole('heading', { name: 'Вы записаны' }).waitFor({ timeout: 5000 })
    await client.getByRole('main').getByRole('link', { name: 'Мои записи' }).click()
    await button(client, 'Отменить').waitFor()

    await owner.getByRole('link', { name: 'Клиенты' }).click()
    await owner.getByText('Михаил Орлов').waitFor()
    await button(client, 'Отменить').click()
    await button(client, 'Отменить запись').click()
    await client.getByText('Нет предстоящих записей').waitFor()
    await owner.reload()
    await owner.getByText('Пока нет записей').waitFor()
    await client.goto(url)
    await hours.getByRole('button', { name: time, exact: true }).waitFor()
    return 'OK: registration, publication, booking, owner agenda, cancellation and seat release'
  } finally {
    await client.close()
    await owner.close()
  }
}
