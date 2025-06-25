import { Injectable } from '@angular/core';
import { CanActivate, Router } from '@angular/router';
import { HttpClient } from '@angular/common/http';
import { Observable, of } from 'rxjs';
import { map, catchError } from 'rxjs/operators';
import { environment } from '../environments/environment';

@Injectable({ providedIn: 'root' })
export class PublicGuard implements CanActivate {
  constructor(private http: HttpClient, private router: Router) {}

  canActivate(): Observable<boolean> {
    return this.http.get(`${environment.apiBaseUrl}/auth/check`, {
      withCredentials: true
    }).pipe(
      map(() => {
        return false;
      }),
      catchError(() => {
        return of(true);
      })
    );
  }
}
