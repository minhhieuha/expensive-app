import { test, expect } from '@playwright/test';

test.describe('CSV Export E2E', () => {
  const timestamp = Date.now();
  const userA = {
    email: `export_a_${timestamp}@example.com`,
    password: 'password123',
  };
  const userB = {
    email: `export_b_${timestamp}@example.com`,
    password: 'password123',
  };

  test('exports UTF-8 BOM CSV with Vietnamese, quotes, injection prevention, filter, and user isolation', async ({ playwright }) => {
    const baseURL = process.env['BASE_URL'] || `http://127.0.0.1:${process.env['PORT'] || '8088'}`;

    const ctxA = await playwright.request.newContext({
      baseURL,
      extraHTTPHeaders: { 'X-Requested-With': 'expense-app' },
    });
    const ctxB = await playwright.request.newContext({
      baseURL,
      extraHTTPHeaders: { 'X-Requested-With': 'expense-app' },
    });

    expect((await ctxA.post('/api/auth/register', { data: userA })).status()).toBe(201);
    expect((await ctxB.post('/api/auth/register', { data: userB })).status()).toBe(201);

    const catsA = await (await ctxA.get('/api/categories?kind=expense')).json();
    const catExpA = catsA[0].id;
    const catsB = await (await ctxB.get('/api/categories?kind=expense')).json();
    const catExpB = catsB[0].id;

    // User A tạo 2 giao dịch
    expect(
      (
        await ctxA.post('/api/transactions', {
          data: {
            category_id: catExpA,
            type: 'expense',
            amount: 55000,
            occurred_on: '2026-11-20',
            note: 'Cà phê, "đặc biệt"',
          },
        })
      ).status()
    ).toBe(201);

    expect(
      (
        await ctxA.post('/api/transactions', {
          data: {
            category_id: catExpA,
            type: 'expense',
            amount: 12000,
            occurred_on: '2026-11-21',
            note: '=1+1',
          },
        })
      ).status()
    ).toBe(201);

    // User B tạo 1 giao dịch
    expect(
      (
        await ctxB.post('/api/transactions', {
          data: {
            category_id: catExpB,
            type: 'expense',
            amount: 999999,
            occurred_on: '2026-11-20',
            note: 'Du lieu bi mat B',
          },
        })
      ).status()
    ).toBe(201);

    // Export toàn bộ của User A
    const exportResp = await ctxA.get('/api/transactions/export');
    expect(exportResp.status()).toBe(200);
    expect(exportResp.headers()['content-type']).toContain('text/csv');
    expect(exportResp.headers()['content-disposition']).toContain('transactions.csv');

    const bodyBuf = await exportResp.body();
    expect(bodyBuf[0]).toBe(0xef);
    expect(bodyBuf[1]).toBe(0xbb);
    expect(bodyBuf[2]).toBe(0xbf);

    const csvText = bodyBuf.subarray(3).toString('utf8');
    expect(csvText).toContain('date,type,category,amount,note');
    expect(csvText).toContain('"Cà phê, ""đặc biệt"""');
    expect(csvText).toContain("'=1+1");
    expect(csvText).not.toContain('Du lieu bi mat B');

    // Export kèm filter q
    const filteredResp = await ctxA.get('/api/transactions/export?q=Cà phê');
    expect(filteredResp.status()).toBe(200);
    const filteredText = (await filteredResp.body()).subarray(3).toString('utf8');
    expect(filteredText).toContain('"Cà phê, ""đặc biệt"""');
    expect(filteredText).not.toContain("'=1+1");

    await ctxA.dispose();
    await ctxB.dispose();
  });
});