import { Component } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { environment } from '../../environments/environment';
import { FormsModule } from '@angular/forms';
import { CommonModule } from '@angular/common';
import { RouterModule, Router } from '@angular/router';
import { ChangeDetectorRef } from '@angular/core';

@Component({
  selector: 'app-register',
  imports: [FormsModule, CommonModule, RouterModule],
  templateUrl: './register.html',
  styleUrl: './register.scss'
})
export class Register {
  name: string = '';
  email: string = '';
  password: string = '';
  encryptionKey: string = '';
  message: string = '';
  loading: boolean = false;

  constructor(
    private http: HttpClient,
    private router: Router,
    private cdr: ChangeDetectorRef
  ) {
    this.generateEncryptionKey();
  }

  generateEncryptionKey() {
    const chars = '0123456789abcdef';
    let result = '';
    for (let i = 0; i < 64; i++) {
      result += chars.charAt(Math.floor(Math.random() * chars.length));
    }
    this.encryptionKey = result;
  }

  validateEmail(email: string): boolean {
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    return emailRegex.test(email);
  }

  onEmailInput() {}

  register() {
    // Validate and clean email
    const cleanEmail = this.email.toLowerCase().trim();
    
    if (!this.validateEmail(cleanEmail)) {
      this.message = 'Please enter a valid email address.';
      return;
    }

    this.loading = true;
    this.message = '';
    const payload = {
      name: this.name.trim(),
      email: cleanEmail,
      password: this.password,
      encryptionKey: this.encryptionKey
    };
    const headers = new HttpHeaders({ 'Content-Type': 'application/json' });
    this.http.post(`${environment.apiBaseUrl}/user`, payload, { headers })
      .subscribe({
        next: (res) => {
          this.message = 'Registration successful!';
          this.loading = false;
          this.router.navigate(['/login']);
          this.cdr.detectChanges();
        },
        error: (err) => {
          this.message = err.error?.message || 'Registration failed.';
          this.loading = false;
          this.cdr.detectChanges();
        }
      });
  }
}
