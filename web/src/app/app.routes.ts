import { Routes } from '@angular/router';
import { DashboardComponent } from './dashboard/dashboard.component';

export const routes: Routes = [
    {
        path: 'Dash',
        loadComponent: () => import('./dashboard/dashboard.component').then((r) => r.DashboardComponent),
    }
];
