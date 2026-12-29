import { Routes } from '@angular/router';

export const routes: Routes = [
    {
        path: 'Dash',
        loadComponent: () => import('./dashboard/dashboard').then((r) => r.Dashboard),
    }
];
