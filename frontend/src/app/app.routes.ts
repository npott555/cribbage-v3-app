import { Routes } from '@angular/router';
import { ScoreHandComponent } from './pages/score-hand.component';
import { ExpectedValueComponent } from './pages/discard-analysis.component';
import { GameTypeComponent } from './pages/game-type.component';
import { PlayPhaseTestComponent } from './pages/play-phase-test.component';
import { DealerCutComponent } from './pages/game-dealer.component';
import { AuthComponent } from './pages/auth.component';
import { CreateGameComponent } from './pages/game-create.component';

export const routes: Routes = [
  { path: 'auth', component: AuthComponent },
  { path: 'dealer-test', component: DealerCutComponent },
  { path: 'game', component: CreateGameComponent },
  { path: 'game-type', component: GameTypeComponent },
  { path: 'discard-analysis', component: ExpectedValueComponent },
  { path: 'play-phase-test', component: PlayPhaseTestComponent },
  { path: 'score-hand', component: ScoreHandComponent },
  { path: '', pathMatch: 'full', redirectTo: 'discard-analysis' },
];
