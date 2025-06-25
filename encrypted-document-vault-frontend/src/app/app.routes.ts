import { Routes } from '@angular/router';
import { UploadDoc } from './../upload-doc/upload-doc';
import { Auth } from './../auth/auth';
import { ViewDoc } from './../view-doc/view-doc';
import { ShareDoc } from './../share-doc/share-doc';
import { AllSharedLinks } from './../all-shared-links/all-shared-links';
import { Register } from './../auth/register/register';
import { AuthGuard } from './../auth/auth.guard';
import { PublicGuard } from './../auth/public.guard';

export const routes: Routes = [
  {
    path: '', redirectTo: '/share-doc', pathMatch: 'full',
  },
  { path: 'login', component: Auth, canActivate: [PublicGuard] },
  { path: 'register', component: Register, canActivate: [PublicGuard] },
  { path: 'upload-doc', component: UploadDoc, canActivate: [AuthGuard] },
  { path: 'view/:id', component: ViewDoc },
  { path: 'share-doc', component: ShareDoc, canActivate: [AuthGuard] },
  { path: 'shared-links', component: AllSharedLinks, canActivate: [AuthGuard] },
  {
    path: '**', redirectTo: 'share-doc', pathMatch: 'full'
  }
];

