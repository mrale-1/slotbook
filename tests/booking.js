// Playwright CLI run-code. Use an isolated local instance with the demo webhook.
async page => {
  const { origin, hostname } = new URL(page.url())
  if (!['localhost', '127.0.0.1'].includes(hostname)) throw new Error('Use a local demo')
  const browser = page.context().browser()
  const owner = await browser.newPage({ viewport: { width: 390, height: 844 } })
  const client = await browser.newPage({ viewport: { width: 375, height: 812 } })
  const button = (p, name) => p.getByRole('button', { name, exact: true })
  const number = String(Date.now()).slice(-8)
  const ownerPhone = '+700' + number

  async function identify(p, first, last, phone, action) {
    await p.getByLabel('Имя', { exact: true }).fill(first)
    await p.getByLabel('Фамилия').fill(last)
    await p.getByLabel('Телефон').fill(phone)
    await button(p, 'Продолжить').click()
    await p.getByLabel('Код подтверждения').fill('0000')
    await button(p, action).click()
  }

  try {
    await owner.goto(origin + '/demo/webhooks')
    await button(owner, 'Отправить тест').click()
    await owner.getByText('HTTP 204').waitFor()
    await owner.goto(origin + '/login')
    const phone = owner.getByLabel('Телефон')
    await phone.pressSequentially('800' + number)
    if (!/^\+7 \(\d{3}\) \d{3}-\d{2}-\d{2}$/.test(await phone.inputValue())) throw new Error('Missing phone mask')
    await button(owner, 'Продолжить').click()
    await owner.getByText(/Аккаунт не найден/).waitFor()
    if (await owner.getByLabel('Код подтверждения').count()) throw new Error('Code requested for an unknown account')

    await owner.goto(origin)
    await identify(owner, 'Анна', 'Соколова', ownerPhone, 'Создать календарь')
    await owner.getByLabel('Понедельник, конец 1').selectOption('840')
    await button(owner, 'Понедельник, добавить интервал').click()
    await owner.getByLabel('Понедельник, начало 2').selectOption('960')
    await owner.getByLabel('Понедельник, конец 2').selectOption('1200')
    await button(owner, 'Понедельник, применить часы ко всем рабочим дням').click()
    await button(owner, 'Опубликовать расписание').click()
    await button(owner, 'Скопировать ссылку').waitFor()
    if (await owner.evaluate(() => window.scrollY > 0)) throw new Error('Link is outside the viewport')
    const url = await owner.getByRole('link', { name: 'Открыть' }).getAttribute('href')
    await client.goto(url)
    await button(client, 'Следующий месяц').click()
    const hours = client.getByRole('region', { name: 'Свободное время' })
    const times = await hours.getByRole('button').allTextContents()
    if (times.length !== 9 || times.some(t => /14:00|15:00/.test(t))) throw new Error('Wrong intervals: ' + times)
    const slot = hours.getByRole('button', { name: '16:00', exact: true })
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
    await button(client, 'Следующий месяц').click()
    await slot.waitFor()

    await button(owner, 'Выйти').click()
    await phone.fill(ownerPhone)
    await button(owner, 'Продолжить').click()
    await owner.getByLabel('Код подтверждения').fill('0000')
    await button(owner, 'Войти').click()
    await owner.getByLabel('Понедельник, начало 2').waitFor()
    return 'OK: webhook, phone, login, split schedule, booking, owner agenda, cancellation and seat release'
  } finally {
    await client.close()
    await owner.close()
  }
}
