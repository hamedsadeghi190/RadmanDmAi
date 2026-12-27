import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { catchError, from, switchMap, throwError } from 'rxjs';
import { AuthService } from './auth.service';

export const authInterceptor: HttpInterceptorFn = (request, next) => {
  const auth = inject(AuthService);
  const token = auth.accessToken();
  const authorized = request.clone({
    headers: token ? request.headers.set('Authorization', `Bearer ${token}`) : request.headers,
    withCredentials: true
  });

  return next(authorized).pipe(catchError(error => {
    if (!(error instanceof HttpErrorResponse) || error.status !== 401 ||
        !token || request.url.includes('/api/v1/auth/')) {
      return throwError(() => error);
    }

    return from(auth.refreshAccessToken()).pipe(
      switchMap(refreshed => {
        if (!refreshed || !auth.accessToken()) return throwError(() => error);
        const retry = request.clone({
          headers: request.headers.set('Authorization', `Bearer ${auth.accessToken()}`),
          withCredentials: true
        });
        return next(retry);
      })
    );
  }));
};