import { test, expect } from '@playwright/test';

test.describe('Full UI Flow & Multi-User Isolation E2E', () => {
  const timestamp = Date.now();
  const userA = {
    email: `ui_user_a_${timestamp}@example.com`,
    password: 'password123',
  };
  const userB = {
    email: `ui_user_b_${timestamp}@example.com`,
    password: 'password123',
  };

  test('register -> create transaction -> verify dashboard & two-user UI isolation', async ({ browser }) => {
    // 1. User A đăng ký qua UI
    const ctxA = await browser.newContext();
    const pageA = await ctxA.newPage();

    await pageA.goto('/register');
    await pageA.fill('#reg-email', userA.email);
    await pageA.fill('#reg-password', userA.password);
    await pageA.fill('#reg-confirm', userA.password);
    await pageA.click('button[type="submit"]');

    // Sau đăng ký chuyển về Dashboard
    await expect(pageA).toHaveURL(/\/$/);
    await expect(pageA.getByText('Bảng điều khiển & Báo cáo')).toBeVisible();

    // 2. Thêm giao dịch mới qua UI
    await pageA.goto('/transactions/new');
    await expect(pageA.getByText('Ghi chép giao dịch mới')).toBeVisible();

    // Đợi danh mục load xong và chọn danh mục đầu tiên nếu chưa chọn
    const catSelect = pageA.locator('#category_id');
    await expect(catSelect.locator('option')).not.toHaveCount(1);
    await pageA.fill('#amount', '120000');
    await pageA.fill('#note', 'Cơm trưa E2E');
    await pageA.click('button[type="submit"]');

    // Quay về danh sách giao dịch và thấy khoản vừa thêm
    await expect(pageA).toHaveURL(/\/transactions$/);
    await expect(pageA.locator('.tx-table')).toContainText('Cơm trưa E2E');

    // 3. Kiểm tra Dashboard cập nhật tổng chi phí và vẽ canvas
    await pageA.goto('/');
    await expect(pageA.locator('.expense-card')).toContainText('120.000');

    // 4. User B đăng ký trên context trình duyệt tách biệt -> không thấy dữ liệu của User A
    const ctxB = await browser.newContext();
    const pageB = await ctxB.newPage();

    await pageB.goto('/register');
    await pageB.fill('#reg-email', userB.email);
    await pageB.fill('#reg-password', userB.password);
    await pageB.fill('#reg-confirm', userB.password);
    await pageB.click('button[type="submit"]');

    await expect(pageB).toHaveURL(/\/$/);
    await expect(pageB.locator('.expense-card')).toContainText('0 ₫');

    await pageB.goto('/transactions');
    await expect(pageB.getByText('Không có giao dịch nào phù hợp với bộ lọc.')).toBeVisible();
    await expect(pageB.locator('body')).not.toContainText('Cơm trưa E2E');

    await ctxA.close();
    await ctxB.close();
  });
});