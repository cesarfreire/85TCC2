import { test, expect } from '@playwright/test';

test('deve realizar um agendamento e visualizar na lista', async ({ page }) => {
  // 1. Ir para a página inicial (agendar)
  await page.goto('http://localhost:8000/');

  // 2. Preencher o formulário
  await page.fill('#nome', 'Junie Test');
  await page.fill('#data', '2026-12-25');
  await page.fill('#hora', '15:30');
  await page.fill('#descricao', 'Teste automatizado com Playwright');

  // 3. Clicar no botão de agendar
  await page.click('button[type="submit"]');

  // 4. Verificar se a mensagem de sucesso aparece
  const message = page.locator('#message');
  await expect(message).toHaveText('Agendamento realizado com sucesso!', { timeout: 10000 });

  // 5. Ir para a página de visualização
  await page.click('a[href="view.html"]');

  // 6. Verificar se o agendamento aparece na lista
  await expect(page.locator('.agendamento-card')).toContainText('Junie Test');
  await expect(page.locator('.agendamento-card')).toContainText('2026-12-25');
  await expect(page.locator('.agendamento-card')).toContainText('15:30');
});
