import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { provideRouter, Router } from '@angular/router';
import { By } from '@angular/platform-browser';
import { NgForm } from '@angular/forms';
import { MatSnackBar } from '@angular/material/snack-bar';
import { of, Subject, throwError } from 'rxjs';

import { LoginPage } from './login.page';
import { UserService } from '../services/user.service';

describe('LoginPage', () => {
  let component: LoginPage;
  let fixture: ComponentFixture<LoginPage>;
  let userServiceSpy: jasmine.SpyObj<UserService>;
  let snackBarSpy: jasmine.SpyObj<MatSnackBar>;
  let router: Router;

  beforeEach(async () => {
    userServiceSpy = jasmine.createSpyObj<UserService>('UserService', [
      'authenticateUser',
      'createUser'
    ]);
    snackBarSpy = jasmine.createSpyObj<MatSnackBar>('MatSnackBar', ['open']);

    await TestBed.configureTestingModule({
      imports: [LoginPage],
      providers: [
        provideZonelessChangeDetection(),
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([]),
        { provide: UserService, useValue: userServiceSpy },
        { provide: MatSnackBar, useValue: snackBarSpy }
      ]
    })
    .compileComponents();

    router = TestBed.inject(Router);
    spyOn(router, 'navigate').and.returnValue(Promise.resolve(true));

    fixture = TestBed.createComponent(LoginPage);
    component = fixture.componentInstance;
    await fixture.whenStable();
  });

  function setInputValue(selector: string, value: string) {
    const input = fixture.nativeElement.querySelector(selector) as HTMLInputElement;
    input.value = value;
    input.dispatchEvent(new Event('input'));
    return input;
  }

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('should render inline login error banner on async HTTP error', async () => {
    const response$ = new Subject<any>();
    userServiceSpy.authenticateUser.and.returnValue(response$.asObservable());

    setInputValue('#login-username', 'testuser');
    setInputValue('#login-password', 'wrongpass');
    await fixture.whenStable();

    const forms = fixture.nativeElement.querySelectorAll('form');
    forms[0].dispatchEvent(new Event('submit'));

    // Emit HTTP error asynchronously after submit to verify zoneless signal change detection.
    response$.error({ status: 401, error: { error: 'Invalid username or password' } });
    await fixture.whenStable();

    const errorEl = fixture.nativeElement.querySelector('.login-error') as HTMLElement | null;
    expect(errorEl).withContext('Expected inline login error element to be rendered').not.toBeNull();
    expect(errorEl!.textContent?.trim()).toBe('Invalid username or password');
  });

  it('should render inline register error banner on async HTTP error', async () => {
    userServiceSpy.createUser.and.returnValue(
      throwError(() => ({ status: 409, error: { error: 'username already taken' } }))
    );

    setInputValue('#reg-display-name', 'Test User');
    setInputValue('#reg-username', 'player123');
    setInputValue('#reg-password', 'secret123');
    setInputValue('#reg-confirm-password', 'secret123');
    await fixture.whenStable();

    const forms = fixture.nativeElement.querySelectorAll('form');
    forms[1].dispatchEvent(new Event('submit'));
    await fixture.whenStable();

    const errorEl = fixture.nativeElement.querySelector('.register-error') as HTMLElement | null;
    expect(errorEl).withContext('Expected inline register error element to be rendered').not.toBeNull();
    expect(errorEl!.textContent?.trim()).toBe('username already taken');
  });

  it('should allow alphanumeric usernames in register form and invoke createUser', async () => {
    userServiceSpy.createUser.and.returnValue(of({ id: 42, displayName: 'Player One' } as any));

    setInputValue('#reg-display-name', 'Player One');
    const usernameInput = setInputValue('#reg-username', 'player123');
    setInputValue('#reg-password', 'password123');
    setInputValue('#reg-confirm-password', 'password123');
    await fixture.whenStable();

    const ngForms = fixture.debugElement.queryAll(By.directive(NgForm)).map(de => de.injector.get(NgForm));
    const registerForm = ngForms[1];

    expect(usernameInput.validity.valid).toBeTrue();
    expect(registerForm.valid).toBeTrue();

    const forms = fixture.nativeElement.querySelectorAll('form');
    forms[1].dispatchEvent(new Event('submit'));
    await fixture.whenStable();

    expect(userServiceSpy.createUser).toHaveBeenCalledOnceWith({
      displayName: 'Player One',
      username: 'player123',
      password: 'password123'
    } as any);
    expect(component.registerError()).toBeNull();
  });

  it('should reject usernames with invalid characters in register form', async () => {
    setInputValue('#reg-display-name', 'Player One');
    const usernameInput = setInputValue('#reg-username', 'player_1');
    setInputValue('#reg-password', 'password123');
    setInputValue('#reg-confirm-password', 'password123');
    await fixture.whenStable();

    const ngForms = fixture.debugElement.queryAll(By.directive(NgForm)).map(de => de.injector.get(NgForm));
    const registerForm = ngForms[1];

    expect(usernameInput.validity.patternMismatch).toBeTrue();
    expect(registerForm.valid).toBeFalse();

    const forms = fixture.nativeElement.querySelectorAll('form');
    forms[1].dispatchEvent(new Event('submit'));
    await fixture.whenStable();

    expect(userServiceSpy.createUser).not.toHaveBeenCalled();
    const errorEl = fixture.nativeElement.querySelector('.register-error') as HTMLElement | null;
    expect(errorEl).not.toBeNull();
    expect(errorEl!.textContent?.trim()).toBe('Username can only contain letters and numbers');
  });

  it('should reject usernames with out-of-range lengths in register form', async () => {
    setInputValue('#reg-display-name', 'Player One');
    setInputValue('#reg-username', 'abc');
    setInputValue('#reg-password', 'password123');
    setInputValue('#reg-confirm-password', 'password123');
    await fixture.whenStable();

    const ngForms = fixture.debugElement.queryAll(By.directive(NgForm)).map(de => de.injector.get(NgForm));
    const registerForm = ngForms[1];
    expect(registerForm.valid).toBeFalse();

    const forms = fixture.nativeElement.querySelectorAll('form');
    forms[1].dispatchEvent(new Event('submit'));
    await fixture.whenStable();

    expect(userServiceSpy.createUser).not.toHaveBeenCalled();
    const errorEl = fixture.nativeElement.querySelector('.register-error') as HTMLElement | null;
    expect(errorEl).not.toBeNull();
    expect(errorEl!.textContent?.trim()).toBe('Username must be from 5 to 32 characters long');

    // Also verify username longer than 32 characters is rejected
    component.registerData.username = 'a'.repeat(33);
    component.onRegister();
    await fixture.whenStable();

    expect(userServiceSpy.createUser).not.toHaveBeenCalled();
    expect(component.registerError()).toBe('Username must be from 5 to 32 characters long');
  });
});
