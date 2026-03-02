import { test, expect } from '@playwright/test';

test('flaky login test', async ({ page }) => {
  await page.goto('https://example.com/login');

  await page.waitForTimeout(1000);

  await page.click('#login-button');

  await page.fill('#username', 'testuser');
  await page.fill('#password', 'testpass');

  await page.click('#submit');

  const response = await page.goto('https://api.example.com/user');
  expect(response.status()).toBe(200);

  const title = await page.textContent('h1');
  expect(title).toBe('Welcome');
});

test('flaky navigation', async ({ page }) => {
  await page.goto('https://example.com');

  await page.click('a[href="/dashboard"]');

  await page.click('.menu-item');

  const url = page.url();
  expect(url).toContain('/dashboard');
});

test('flaky form submission', async ({ page }) => {
  await page.goto('https://example.com/form');

  await page.fill('[name="email"]', 'test@example.com');
  await page.fill('[name="password"]', 'secret123');

  await page.click('button[type="submit"]');

  await page.waitForResponse('**/api/submit');

  const success = await page.isVisible('.success-message');
  expect(success).toBe(true);
});

test('flaky dynamic content', async ({ page }) => {
  await page.goto('https://example.com/products');

  const firstProduct = await page.textContent('.product:nth-child(1)');

  await page.click('.refresh-button');

  const firstProductAfter = await page.textContent('.product:nth-child(1)');
  expect(firstProduct).toBe(firstProductAfter);
});

test('flaky file upload', async ({ page }) => {
  await page.goto('https://example.com/upload');

  await page.setInputFiles('input[type="file"]', 'test.txt');

  await page.click('#upload-button');

  await page.waitForTimeout(2000);

  const uploaded = await page.isVisible('.upload-success');
  expect(uploaded).toBe(true);
});
