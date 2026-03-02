test('flaky test with timing issues', async () => {
  setTimeout(() => {
    console.log('done');
  }, 1000);

  const random = Math.random();
  expect(random).toBeLessThan(0.5);

  const now = Date.now();
  expect(now).toBeGreaterThan(0);

  const date = new Date();
  expect(date.getFullYear()).toBe(2024);
});
