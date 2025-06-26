import { CommonModule } from '@angular/common';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { ChangeDetectorRef, Component } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router, RouterModule } from '@angular/router';
import { environment } from './../environments/environment';
import { CookiesService } from '../core/cookies.service';

@Component({
  selector: 'app-auth',
  standalone: true,
  imports: [FormsModule, CommonModule, RouterModule],
  templateUrl: './auth.html',
  styleUrl: './auth.scss'
})
export class Auth {
  email: string = '';
  password: string = '';
  errorMessage: string = '';

  constructor(
    private router: Router,
    private http: HttpClient,
    private cdr: ChangeDetectorRef,
    private cookiesService: CookiesService
  ) { }

  getUserId(): string | null {
    return this.cookiesService.getCookie('userId');
  }

  validateEmail(email: string): boolean {
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    return emailRegex.test(email);
  }

  onEmailInput() {}

  login() {
    // Validate and clean email
    const cleanEmail = this.email.toLowerCase().trim();
    
    if (!this.validateEmail(cleanEmail)) {
      this.errorMessage = 'Please enter a valid email address.';
      this.cdr.detectChanges();
      return;
    }

    const loginData = {
      email: cleanEmail,
      password: this.password
    };

    const headers = new HttpHeaders({
      'Content-Type': 'application/json'
    });

    this.http.post(`${environment.apiBaseUrl}/user/login`, loginData, { headers })
      .subscribe({
        next: (response: any) => {
          if (response.id) {
            // Store authentication state locally to work around cookie issues
            this.cookiesService.setCookie('userId', response.id?.toString());
            this.cookiesService.setCookie('isLoggedIn', 'true');
            
            // Also store in localStorage as backup
            localStorage.setItem('userId', response.id?.toString());
            localStorage.setItem('isLoggedIn', 'true');
            
            this.router.navigate(['/share-doc']);
          } else {
            this.errorMessage = 'Login failed: Invalid response from server';
            this.cdr.detectChanges();
          }
        },
        error: (error) => {
          console.error('Login failed:', error);
          this.errorMessage = error.error?.message || 'Login failed. Please try again.';
          this.cdr.detectChanges();
        }
      });
  }
}
