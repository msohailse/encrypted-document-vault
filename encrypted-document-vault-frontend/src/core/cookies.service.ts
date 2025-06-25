import { Injectable } from '@angular/core';
import { Router } from '@angular/router';
import { HttpClient } from '@angular/common/http';
import { environment } from '../environments/environment';

@Injectable({
  providedIn: 'root'
})
export class CookiesService {

  constructor(
    private router: Router,
    private http: HttpClient
  ) {}

  setCookie(key: string, value: string, days: number = 7) {
    const d = new Date();
    d.setTime(d.getTime() + (days * 24 * 60 * 60 * 1000));
    const expires = `expires=${d.toUTCString()}`;
    document.cookie = `${key}=${value};${expires};path=/`;
  }

  getCookie(key: string): string | null {
    const name = key + "=";
    const decodedCookie = decodeURIComponent(document.cookie);
    const ca = decodedCookie.split(';');
    for(let i = 0; i < ca.length; i++) {
      let c = ca[i];
      while (c.charAt(0) == ' ') {
        c = c.substring(1);
      }
      if (c.indexOf(name) == 0) {
        return c.substring(name.length, c.length);
      }
    }
    return null;
  }

  setItemUserId(userId: string) {
    this.setCookie('userId', userId);
  }

  getUserId(): string | null {
    return this.getCookie('userId');
  }

  deleteCookie(name: string) {
    document.cookie = `${name}=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/;`;
  }

  logout() {
    // Call backend logout endpoint
    this.http.post(`${environment.apiBaseUrl}/user/logout`, {}).subscribe({
      next: () => {
        this.clearAllAuthCookies();
        this.router.navigate(['/login']);
      },
      error: () => {
        // Even if the backend call fails, clear cookies and redirect
        this.clearAllAuthCookies();
        this.router.navigate(['/login']);
      }
    });
  }

  private clearAllAuthCookies() {
    this.deleteCookie('userId');
    this.deleteCookie('isLoggedIn');
    this.deleteCookie('token');
  }
}
