import { Component, OnInit } from '@angular/core';
import { JsonPipe } from '@angular/common';

import { Card, formatCard } from '../core/models/card';
import { PlayPhaseSubmitResponse, RandomPlayResponse } from '../core/models/play-phase';
import { PlayPhaseService } from '../core/services/play-phase.service';

@Component({
  selector: 'app-play-phase-test',
  standalone: true,
  imports: [JsonPipe],
  template: `
    <section class="page-panel">
      <div class="page-heading">
        <div>
          <p class="eyebrow">Development testing</p>
          <h1>Play Phase</h1>
        </div>
        <button type="button" class="secondary action-button" (click)="generateRandomPlay()" [disabled]="loading">
          New Random State
        </button>
      </div>

      <!-- Display PlayState and Hand if backend successfully serves it -->
      @if (randomPlay) {
        <section class="play-summary">
          <div>
            <h2>Pile Sum</h2>
            <p class="count">{{ randomPlay.playState.sum }}</p>
          </div>
          <div>
            <h2>Cards Played</h2>
            <div class="card-row">
              @for (card of randomPlay.playState.cardPile; track card.code) {
                <span class="card-display" [class.red]="isRed(card)">{{ formatCard(card) }}</span>
              }
            </div>
          </div>
        </section>

        <section class="choice-panel">
          <h2>Your Remaining Hand</h2>
          <div class="card-row">
            @for (card of randomPlay.playHand; track card.code) {
              <button
                type="button"
                class="card-choice"
                [class.red]="isRed(card)"
                [class.selected]="selectedCard?.code === card.code"
                (click)="selectCard(card)"
                [attr.aria-pressed]="selectedCard?.code === card.code"
              >
                <span>{{ card.rank }}</span>
                <small>{{ suitSymbol(card) }}</small>
              </button>
            }

            <button
              type="button"
              class="go-choice"
              [class.selected]="goSelected"
              (click)="selectGo()"
              [attr.aria-pressed]="goSelected"
            >
              Go
            </button>
          </div>
        </section>

        <div class="actions">
          <span>{{ selectedLabel }}</span>
          <button type="button" (click)="submitPlay()" [disabled]="!hasSelection || loading">
            Submit
          </button>
        </div>
      } @else {
        <p>Loading random play scenario...</p>
      }

      @if (response) {
        <p class="response-message">{{ response.message }}</p>
      }

      @if (randomPlay) {
        <pre>{{ randomPlay | json }}</pre>
      }
    </section>
  `,
  styles: [`
    .action-button {
      border: 1px solid #1d5f99;
      border-radius: 8px;
      cursor: pointer;
      font-weight: 700;
      padding: 10px 14px;
    }

    .action-button.secondary {
      background: #fff;
      color: #1d5f99;
    }

    .action-button:disabled {
      cursor: not-allowed;
      opacity: 0.5;
    }

    .play-summary {
      display: grid;
      gap: 18px;
      grid-template-columns: 160px 1fr;
      margin-bottom: 24px;
    }

    h2 {
      color: #5d6471;
      font-size: 0.78rem;
      margin: 0 0 8px;
      text-transform: uppercase;
    }

    .count {
      font-size: 2rem;
      font-weight: 800;
      margin: 0;
    }

    .card-row {
      display: flex;
      flex-wrap: wrap;
      gap: 10px;
    }

    .card-display,
    .card-choice,
    .go-choice {
      align-items: center;
      background: #fff;
      border: 1px solid #c8ced8;
      border-radius: 5px;
      color: #1c2430;
      display: inline-flex;
      font-weight: 800;
      justify-content: center;
      min-height: 70px;
      min-width: 50px;
    }

    .card-display.red,
    .card-choice.red {
      color: #b42432;
    }

    .card-choice {
      aspect-ratio: 5 / 7;
      cursor: pointer;
      flex-direction: column;
      font: inherit;
    }

    .card-choice small {
      font-size: 1.45rem;
      line-height: 1;
    }

    .go-choice {
      cursor: pointer;
      font: inherit;
      padding: 0 18px;
    }

    .card-choice.selected,
    .go-choice.selected {
      background: #eaf3fb;
      border-color: #1d5f99;
      box-shadow: inset 0 0 0 2px #1d5f99;
    }

    .response-message {
      background: #e7f6ec;
      border: 1px solid #9ed7ae;
      border-radius: 8px;
      color: #245b34;
      font-weight: 700;
      margin: 20px 0 0;
      padding: 12px;
    }

    @media (max-width: 720px) {
      .play-summary {
        grid-template-columns: 1fr;
      }
    }
  `],
})
export class PlayPhaseTestComponent implements OnInit {
  randomPlay?: RandomPlayResponse;
  selectedCard?: Card;
  goSelected = false;
  loading = false;
  response?: PlayPhaseSubmitResponse;

  constructor(private readonly playPhase: PlayPhaseService) {}

  ngOnInit(): void {
    this.generateRandomPlay();
  }

  get hasSelection(): boolean {
    return !!this.selectedCard || this.goSelected;
  }

  get selectedLabel(): string {
    if (this.selectedCard) {
      return `Selected ${this.formatCard(this.selectedCard)}`;
    }
    return this.goSelected ? 'Selected Go' : 'No selection';
  }

  generateRandomPlay(): void {
    this.loading = true;
    this.clearSelection();
    this.response = undefined;
    this.playPhase.getRandomPlay().subscribe({
      next: (randomPlay) => {
        this.randomPlay = randomPlay;
        this.loading = false;
      },
      error: (error) => {
        this.randomPlay = undefined;
        this.response = {
          status: 'error',
          message: error.error?.error ?? 'failed to load random play',
        };
        this.loading = false;
      },
    });
  }

  selectCard(card: Card): void {
    this.selectedCard = card;
    this.goSelected = false;
    this.response = undefined;
  }

  selectGo(): void {
    this.selectedCard = undefined;
    this.goSelected = true;
    this.response = undefined;
  }

  submitPlay(): void {
    if (!this.hasSelection) {
      return;
    }
    if (!this.randomPlay) {
      return;
    }

    this.loading = true;
    const request = {
      ...(this.goSelected ? { go: true } : { selectedCard: this.selectedCard }),
      playState: this.randomPlay.playState,
      playHand: this.randomPlay.playHand,
    };
    this.playPhase.submitPlay(request).subscribe({
      next: (response) => {
        this.response = response;
        this.loading = false;
      },
      error: (error) => {
        this.response = {
          status: 'error',
          message: error.error?.error ?? 'failed to submit play',
        };
        this.loading = false;
      },
    });
  }

  formatCard(card: Card): string {
    return formatCard(card);
  }

  isRed(card: Card): boolean {
    return card.suit === 'hearts' || card.suit === 'diamonds';
  }

  suitSymbol(card: Card): string {
    return formatCard(card).slice(card.rank.length);
  }

  private clearSelection(): void {
    this.selectedCard = undefined;
    this.goSelected = false;
  }
}
