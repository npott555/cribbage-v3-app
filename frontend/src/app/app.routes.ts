import { Routes } from '@angular/router';
import { ScoreHandComponent } from './pages/score-hand.component';
import { ExpectedValueComponent } from './pages/discard-analysis.component';
import { GameTypeComponent } from './pages/game-type.component';

export const routes: Routes = [
  { path: 'game-type', component: GameTypeComponent },
  { path: 'discard-analysis', component: ExpectedValueComponent },
  { path: 'score-hand', component: ScoreHandComponent },
  { path: '', pathMatch: 'full', redirectTo: 'discard-analysis' },
];
