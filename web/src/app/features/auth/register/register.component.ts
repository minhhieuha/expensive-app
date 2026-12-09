import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators, AbstractControl, ValidationErrors } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { AuthService } from '../../../core/auth/auth.service';

function passwordMatchValidator(control: AbstractControl): ValidationErrors | null {
  const password = control.get('password')?.value;
  const confirm = control.get('confirmPassword')?.value;
  if (password && confirm && password !== confirm) {
    return { passwordMismatch: true };
  }
  return null;
}

@Component({
  selector: 'app-register',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink],
  template: `
    <div class="auth-card">
      <h2>Đăng ký tài khoản</h2>

      @if (errorMessage()) {
        <div class="error-alert" role="alert">
          {{ errorMessage() }}
        </div>
      }

      <form [formGroup]="form" (ngSubmit)="onSubmit()">
        <div class="form-group">
          <label for="reg-email">Email</label>
          <input
            id="reg-email"
            type="email"
            formControlName="email"
            placeholder="name@example.com"
          />
          @if (form.controls.email.touched && form.controls.email.invalid) {
            <span class="field-error">Email không hợp lệ</span>
          }
        </div>

        <div class="form-group">
          <label for="reg-password">Mật khẩu</label>
          <input
            id="reg-password"
            type="password"
            formControlName="password"
            placeholder="Tối thiểu 8 ký tự"
          />
          @if (form.controls.password.touched && form.controls.password.invalid) {
            <span class="field-error">Mật khẩu phải từ 8 đến 72 ký tự</span>
          }
        </div>

        <div class="form-group">
          <label for="reg-confirm">Xác nhận mật khẩu</label>
          <input
            id="reg-confirm"
            type="password"
            formControlName="confirmPassword"
            placeholder="Nhập lại mật khẩu"
          />
          @if (form.controls.confirmPassword.touched && form.hasError('passwordMismatch')) {
            <span class="field-error">Mật khẩu xác nhận không khớp</span>
          }
        </div>

        <button type="submit" [disabled]="form.invalid || loading()">
          {{ loading() ? 'Đang tạo tài khoản...' : 'Đăng ký' }}
        </button>
      </form>

      <p class="switch-link">
        Đã có tài khoản? <a routerLink="/login">Đăng nhập</a>
      </p>
    </div>
  `,
  styles: [`
    .auth-card {
      max-width: 420px;
      margin: 2.5rem auto;
      padding: 2rem;
      background: var(--bg-surface);
      border: 1px solid var(--border-color);
      border-radius: var(--radius-lg);
      box-shadow: var(--shadow-md);
    }
    h2 { margin: 0 0 1.5rem; text-align: center; font-size: 1.4rem; color: var(--text-primary); }
    .error-alert {
      background-color: #fef2f2;
      color: #991b1b;
      border: 1px solid #fecaca;
      padding: 0.75rem 1rem;
      border-radius: var(--radius-sm);
      margin-bottom: 1rem;
      font-size: 0.9rem;
    }
    .form-group {
      margin-bottom: 1.15rem;
      display: flex;
      flex-direction: column;
      gap: 0.35rem;
    }
    label { font-size: 0.88rem; font-weight: 600; color: var(--text-secondary); }
    input {
      min-height: 44px;
      padding: 0.55rem 0.85rem;
      border: 1px solid var(--border-color);
      border-radius: var(--radius-sm);
      font-size: 0.95rem;
      font-family: inherit;
    }
    input:focus {
      outline: none;
      border-color: var(--primary);
      box-shadow: 0 0 0 3px rgba(15, 118, 110, 0.14);
    }
    .field-error {
      color: var(--expense);
      font-size: 0.8rem;
    }
    button {
      width: 100%;
      min-height: 44px;
      padding: 0.75rem;
      background-color: var(--primary);
      color: #fff;
      border: none;
      border-radius: var(--radius-sm);
      font-size: 0.95rem;
      font-weight: 600;
      cursor: pointer;
    }
    button:hover:not(:disabled) { background-color: var(--primary-hover); }
    button:disabled { opacity: 0.55; cursor: not-allowed; }
    .switch-link { text-align: center; margin: 1.25rem 0 0; font-size: 0.9rem; color: var(--text-secondary); }
    .switch-link a { color: var(--primary); font-weight: 600; text-decoration: none; }
    @media (max-width: 480px) {
      .auth-card { margin: 1.25rem auto; padding: 1.5rem 1.25rem; }
    }
  `],
})
export class RegisterComponent {
  private readonly fb = inject(FormBuilder);
  private readonly authService = inject(AuthService);
  private readonly router = inject(Router);

  readonly form = this.fb.nonNullable.group(
    {
      email: ['', [Validators.required, Validators.email]],
      password: ['', [Validators.required, Validators.minLength(8), Validators.maxLength(72)]],
      confirmPassword: ['', [Validators.required]],
    },
    { validators: [passwordMatchValidator] }
  );

  readonly loading = signal(false);
  readonly errorMessage = signal('');

  onSubmit(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    this.loading.set(true);
    this.errorMessage.set('');

    const { email, password } = this.form.getRawValue();
    this.authService.register({ email, password }).subscribe({
      next: () => {
        this.loading.set(false);
        this.router.navigate(['/']);
      },
      error: (err: unknown) => {
        this.loading.set(false);
        if (err instanceof HttpErrorResponse) {
          if (err.status === 409) {
            this.errorMessage.set('Email này đã được sử dụng.');
          } else if (err.status === 422) {
            this.errorMessage.set('Dữ liệu không hợp lệ. Vui lòng kiểm tra lại.');
          } else {
            this.errorMessage.set('Đã có lỗi xảy ra. Vui lòng thử lại.');
          }
        } else {
          this.errorMessage.set('Lỗi kết nối máy chủ.');
        }
      },
    });
  }
}