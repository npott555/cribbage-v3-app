import { Component } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [RouterLink, RouterLinkActive, RouterOutlet],
  template: `
    <main class="app-shell">
      <nav class="top-nav" aria-label="Primary">
        <a routerLink="/auth" routerLinkActive="active">Login</a>
        <a routerLink="/discard-analysis" routerLinkActive="active">Discard Analysis</a>
        <a routerLink="/score-hand" routerLinkActive="active">Score Hand</a>
        <a routerLink="/play-phase-test" routerLinkActive="active">Play Phase Test</a>
        <a routerLink="/game-type" routerLinkActive="active">Game Type</a>
        <a routerLink="/dealer-test" routerLinkActive="active">Choose Dealer</a>
        <a routerLink="/game" routerLinkActive="active">New Game </a>
      </nav>
      <router-outlet />
    </main>
  `,
})
export class AppComponent {}
