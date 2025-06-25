import { Injectable } from '@angular/core';
import { CanActivate, Router, ActivatedRouteSnapshot, RouterStateSnapshot } from '@angular/router';
import { CookiesService } from '../core/cookies.service';
import { catchError, map, Observable, of } from 'rxjs';
import { environment } from '../environments/environment';
import { HttpClient } from '@angular/common/http';

@Injectable({ providedIn: 'root' })
export class AuthGuard implements CanActivate {
  constructor(private http: HttpClient, private router: Router, private cookiesService: CookiesService) {}

  canActivate(): Observable<boolean> {
    return this.http.get(`${environment.apiBaseUrl}/auth/check`, {
      withCredentials: true
    }).pipe(
      map(() => {
        return true;
      }),
      catchError(() => {
        this.router.navigate(['/login']);
        return of(false);
      })
    );
  }
} 

