import { Component } from '@angular/core';
import { NewGameResponse } from '../core/models/game';
import { GameService } from '../core/services/game.service';
import { GameVariantService } from '../core/services/game-variant.service';

@Component({
  selector: 'app-create-game',
  standalone: true,
  template: `
    <section class="page-panel">
      <div class="page-heading">
        <div>
          <p class="eyebrow">Create Join Code</p>
          @if (username) {
            <h1>Start a New Game</h1>
          }
          @else {
            <h1>Must Log In to Start a Game!</h1>
          }
        </div>
      </div>

      <div class="actions">
        <button type="button" class="secondary action-button">
          Cancel
        </button>
        <button type="button" (click)="getNewGame()" [disabled]="!username">
          Create New Game
        </button>
        <button type="button" (click)="startGame()"
          [disabled]="!this.result || !this.result.gameId">
          Start
        </button>
      </div>

      @if (result) {
        @if (result.gameId) {
          <p>Game ID: {{ result.gameId }}</p>
          <p>Status: {{ result.status }}</p>
          <p>Seed: {{ result.seed }}</p>
        }
        @else {
          <!-- could not connect, or backend failed-->
          <p>Status: {{ result.status }}</p>
        }
      }
    </section>
  `,
})
// TODO merge the Game Type component
// since the request is bundled with it
export class CreateGameComponent {
  result?: NewGameResponse;
  loading = false;

  constructor(
    private readonly game: GameService,
    readonly gameVariants: GameVariantService,
  ) {}

  /*get username(): string | null {
    return this.auth.username;
  }
  */
  get username(): string | null {
    return localStorage.getItem('authUsername');
  }

  getNewGame(): void {
    this.loading = true;
    this.game.newGame({ gameVariant: this.gameVariants.selectedOption.id }).subscribe({
      next: (result) => {
        this.result = result;
        this.loading = false;
      },
      error: (error) => {
        this.result = {
          gameId: "",
          status: error.error?.error ?? 'error',
          seed: 0,
        }
        this.loading = false;
      }
    })
  }

  startGame(): void {
    // TODO page redirect and POST /api/game/{game_id}/dealer-select
    this.result?.gameId
  }
}