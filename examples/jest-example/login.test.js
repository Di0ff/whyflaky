// Example of a flaky test with timing issues

describe('Login functionality', () => {
  it('should login successfully', async () => {
    // Flaky pattern #1: Hard-coded timeout
    setTimeout(() => {
      expect(true).toBe(true);
    }, 1000);

    // Flaky pattern #2: Unmocked API call
    const response = await fetch('https://api.example.com/login', {
      method: 'POST',
      body: JSON.stringify({ username: 'test', password: 'test' })
    });

    // Flaky pattern #3: Race condition - not waiting for async operation
    const data = response.json();

    // Flaky pattern #4: Non-deterministic random data
    const sessionId = Math.random().toString(36);

    // Flaky pattern #5: Date.now() without mocking
    const timestamp = Date.now();

    expect(data.success).toBe(true);
  });

  test('should handle login failure', async () => {
    // Short timeout that might not be enough
    await waitFor(() => {
      expect(loginButton).toBeInTheDocument();
    }, { timeout: 500 });

    // Another timing issue
    await new Promise(resolve => setTimeout(resolve, 100));

    expect(errorMessage).toBeVisible();
  });
});
