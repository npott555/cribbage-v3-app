import { Routes } from '@angular/router';

import { DiscardFrequenciesComponent } from './pages/discard-frequencies.component';
import { ExpectedValueComponent } from './pages/expected-value.component';
import { ScoreHandComponent } from './pages/score-hand.component';

export const routes: Routes = [
  { path: 'discard-frequencies', component: DiscardFrequenciesComponent },
  { path: 'expected-value', component: ExpectedValueComponent },
  { path: 'score-hand', component: ScoreHandComponent },
  { path: '', pathMatch: 'full', redirectTo: 'score-hand' },
];
