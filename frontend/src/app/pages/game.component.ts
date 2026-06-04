import { Component, OnInit } from '@angular/core';

import { Card, formatCard } from '../core/models/card';
import { DealerCutResponse } from '../core/models/game';
import { GameService } from '../core/services/game.service';

@Component({
  selector: 'app-game',
  standalone: true,
  template: `
    <section class="page-panel">
      <div class="page-heading">
        <div>
          <p class="eyebrow">Human vs COM Player</p>
          <h1>Awesome Cribbage Game</h1>
        </div>
        <button type="button" class="secondary action-button" (click)="reset()" [disabled]="loading">
          Reset
        </button>
      </div>

      <section class="dealer-cut">
        <h2>select one card</h2>
        <div class="deck-grid">
          @for (cardIndex of deckIndexes; track cardIndex) {
            @let reveal = revealedCard(cardIndex);
            <button
              type="button"
              class="blank-card"
              [class.selected]="selectedIndex === cardIndex"
              [class.revealed]="!!reveal"
              [class.red]="reveal && isRed(reveal.card)"
              [disabled]="!!result || loading"
              (click)="selectCard(cardIndex)"
              [attr.aria-pressed]="selectedIndex === cardIndex"
            >
              @if (reveal) {
                <span>{{ reveal.card.rank }}</span>
                <small>{{ suitSymbol(reveal.card) }}</small>
                <em>{{ reveal.owner }}</em>
              }
            </button>
          }
        </div>
      </section>

      <div class="actions">
        <span>{{ selectionLabel }}</span>
        <button type="button" (click)="submitCut()" [disabled]="selectedIndex === undefined || !!result || loading">
          Submit
        </button>
      </div>

      @if (result) {
        <p class="response-message">{{ result.message }}</p>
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

    .dealer-cut h2 {
      color: #5d6471;
      font-size: 0.78rem;
      margin: 0 0 10px;
      text-transform: uppercase;
    }

    .deck-grid {
      display: grid;
      gap: 8px;
      grid-template-columns: repeat(13, minmax(42px, 1fr));
    }

    .blank-card {
      aspect-ratio: 5 / 7;
      background: #fff;
      border: 1px solid #c8ced8;
      border-radius: 5px;
      color: #1c2430;
      cursor: pointer;
      display: flex;
      flex-direction: column;
      font: inherit;
      font-weight: 800;
      align-items: center;
      justify-content: center;
      min-width: 0;
    }

    .blank-card::before {
      color: #aeb8c5;
      content: "";
      display: block;
      height: 26%;
      width: 44%;
      border: 2px solid currentColor;
      border-radius: 50%;
    }

    .blank-card.selected {
      background: #eaf3fb;
      border-color: #1d5f99;
      box-shadow: inset 0 0 0 2px #1d5f99;
    }

    .blank-card.revealed::before {
      display: none;
    }

    .blank-card.red {
      color: #b42432;
    }

    .blank-card span {
      font-size: clamp(0.85rem, 1.6vw, 1.1rem);
    }

    .blank-card small {
      font-size: 1.45rem;
      line-height: 1;
    }

    .blank-card em {
      color: #5d6471;
      font-size: 0.65rem;
      font-style: normal;
      margin-top: 4px;
      text-transform: uppercase;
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

    @media (max-width: 820px) {
      .deck-grid {
        gap: 4px;
        grid-template-columns: repeat(13, minmax(24px, 1fr));
      }

      .blank-card em {
        display: none;
      }
    }
  `],
})
export class GameComponent implements OnInit {
  deckIndexes: number[] = [];
  selectedIndex?: number;
  loading = false;
  result?: DealerCutResponse;

  constructor(private readonly game: GameService) {}

  ngOnInit(): void {
    this.reset();
  }

  get selectionLabel(): string {
    if (this.result) {
      return this.result.dealer === 'human' ? 'You deal first' : 'COM deals first';
    }
    return this.selectedIndex === undefined ? 'Select one card' : `Selected deck position ${this.selectedIndex + 1}`;
  }

  reset(): void {
    this.deckIndexes = this.shuffledIndexes();
    this.selectedIndex = undefined;
    this.result = undefined;
    this.loading = false;
  }

  selectCard(index: number): void {
    this.selectedIndex = index;
  }

  submitCut(): void {
    if (this.selectedIndex === undefined) {
      return;
    }

    this.loading = true;
    this.game.cutForDealer({ selectedIndex: this.selectedIndex }).subscribe({
      next: (result) => {
        this.result = result;
        this.loading = false;
      },
      error: (error) => {
        this.result = {
          status: 'error',
          humanIndex: this.selectedIndex ?? -1,
          comIndex: -1,
          humanCard: { rank: '', suit: 'clubs', value: 0, code: '' },
          comCard: { rank: '', suit: 'clubs', value: 0, code: '' },
          dealer: 'computer',
          message: error.error?.error ?? 'dealer cut failed',
        };
        this.loading = false;
      },
    });
  }

  revealedCard(index: number): { owner: string; card: Card } | undefined {
    if (!this.result) {
      return undefined;
    }
    if (index === this.result.humanIndex) {
      return { owner: 'You', card: this.result.humanCard };
    }
    if (index === this.result.comIndex) {
      return { owner: 'COM', card: this.result.comCard };
    }
    return undefined;
  }

  isRed(card: Card): boolean {
    return card.suit === 'hearts' || card.suit === 'diamonds';
  }

  suitSymbol(card: Card): string {
    return formatCard(card).slice(card.rank.length);
  }

  private shuffledIndexes(): number[] {
    const indexes = Array.from({ length: 52 }, (_, index) => index);
    /*
    for (let i = indexes.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [indexes[i], indexes[j]] = [indexes[j], indexes[i]];
    }
    */
    return indexes;
  }
}
