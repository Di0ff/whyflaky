// Example: Timing-related flaky test

describe('Timing issues', () => {
  test('animation completes', async () => {
    // Flaky: hard-coded timeout that may be too short
    await new Promise(resolve => setTimeout(resolve, 100));

    expect(element.classList.contains('animated')).toBe(true);
  });

  test('waitFor with short timeout', async () => {
    // Flaky: 500ms timeout may not be enough
    await waitFor(() => {
      expect(button).toBeVisible();
    }, { timeout: 500 });
  });

  it('uses sleep in test', () => {
    // Flaky: sleep is a strong indicator of timing issues
    sleep(1000);
    expect(data).toBeDefined();
  });
});
