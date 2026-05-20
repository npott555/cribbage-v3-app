import { Routes } from '@angular/router';
import { ScoreHandComponent } from './pages/score-hand.component';
import { ExpectedValueComponent } from './pages/discard-analysis.component';

export const routes: Routes = [
  { path: 'discard-analysis', component: ExpectedValueComponent },
  { path: 'score-hand', component: ScoreHandComponent },
  { path: '', pathMatch: 'full', redirectTo: 'score-hand' },
];
