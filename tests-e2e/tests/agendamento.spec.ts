import { test, expect } from '@playwright/test';
import { randomDate, randomName, randomTime } from './utils/randomData';

test('deve realizar um agendamento e visualizar na lista', async ({ page }) => {
  // pagina inicial
  await page.goto('/');

  const name = randomName();
  const date = randomDate();
  const time = randomTime();

  // preenche formulario
  await page.fill('#nome', name);
  await page.fill('#data', date);
  await page.fill('#hora', time);
  await page.fill('#descricao', 'Teste automatizado com Playwright');

  // submete o formulario
  await page.click('button[type="submit"]');

  // verifica mensagem de sucesso
  const message = page.locator('#message');
  await expect(message).toHaveText('Agendamento realizado com sucesso!', { timeout: 10000 });

  // navega para a pagina de agendamentos
  await page.click('a[href="/agendamentos"]');

  // verifica se o agendamento aparece na lista
  const card = page.locator('.agendamento-card', { hasText: name });
  await expect(card).toBeVisible();
  await expect(card).toContainText(date);
  await expect(card).toContainText(time);
});

test('deve remover um agendamento da lista', async ({ page }) => {
  await page.goto('/');

  const name = randomName();
  const date = randomDate();
  const time = randomTime();

  // preenche formulario
  await page.fill('#nome', name);
  await page.fill('#data', date);
  await page.fill('#hora', time);
  await page.fill('#descricao', 'Teste de deleção');
  await page.click('button[type="submit"]');

  // verifica mensagem de sucesso
  await expect(page.locator('#message')).toHaveText('Agendamento realizado com sucesso!', { timeout: 10000 });

  // navega para a pagina de agendamentos
  await page.click('a[href="/agendamentos"]');

  // verifica se o agendamento aparece na lista
  const card = page.locator('.agendamento-card', { hasText: name });
  await expect(card).toBeVisible();

  // Lida com o dialog de confirmação
  page.on('dialog', dialog => dialog.accept());
  
  // clica em remover
  await card.locator('button:has-text("Remover")').click();

  // verifica se o agendamento foi removido
  await expect(card).not.toBeVisible();
});
