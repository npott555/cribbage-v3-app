import { Component } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [RouterLink, RouterLinkActive, RouterOutlet],
  template: `
    <main class="app-shell">
      <nav class="top-nav" aria-label="Primary">
        <a routerLink="/score-hand" routerLinkActive="active">Score Hand</a>
        <a routerLink="/expected-value" routerLinkActive="active">Discard Analysis (EV)</a>
        <a routerLink="/discard-frequencies" routerLinkActive="active">Discard Analysis (Table)</a>
      </nav>
      <router-outlet />
    </main>
  `,
})
export class AppComponent {}
