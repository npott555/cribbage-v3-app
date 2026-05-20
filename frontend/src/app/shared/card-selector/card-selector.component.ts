import { Component, EventEmitter, Input, Output } from '@angular/core';
import { NgClass } from '@angular/common';
import { Card, suitSymbols } from '../../core/models/card';

const ranks = [
  { rank: 'A', value: 1 },
  { rank: '2', value: 2 },
  { rank: '3', value: 3 },
  { rank: '4', value: 4 },
  { rank: '5', value: 5 },
  { rank: '6', value: 6 },
  { rank: '7', value: 7 },
  { rank: '8', value: 8 },
  { rank: '9', value: 9 },
  { rank: '10', value: 10 },
  { rank: 'J', value: 10 },
  { rank: 'Q', value: 10 },
  { rank: 'K', value: 10 },
];

const suits: Array<{ suit: Card['suit']; label: string; short: string }> = [
  { suit: 'spades', label: 'Spades', short: suitSymbols.spades },
  { suit: 'clubs', label: 'Clubs', short: suitSymbols.clubs },
  { suit: 'hearts', label: 'Hearts', short: suitSymbols.hearts },
  { suit: 'diamonds', label: 'Diamonds', short: suitSymbols.diamonds },
];

@Component({
  selector: 'app-card-selector',
  standalone: true,
  imports: [NgClass],
  template: `
    <div class="deck" [style.--deck-columns]="13">
      @for (suit of suits; track suit.suit) {
        <div class="suit-label">{{ suit.label }}</div>
        <div class="suit-row">
          @for (rank of ranks; track rank.rank) {
            @let card = makeCard(rank.rank, suit.suit, rank.value, suit.short);
            <button
              type="button"
              class="card-button"
              [class.red]="suit.suit === 'diamonds' || suit.suit === 'hearts'"
              [class.selected]="isSelected(card)"
              [class.highlighted]="isHighlighted(card)"
              [disabled]="!isSelected(card) && selected.length >= maxSelected"
              (click)="toggle(card)"
              [attr.aria-pressed]="isSelected(card)"
            >
              <span>{{ rank.rank }}</span>
              <small>{{ suit.short }}</small>
            </button>
          }
        </div>
      }
    </div>
  `,
  styles: [`
    .deck {
      display: grid;
      gap: 10px;
    }

    .suit-label {
      color: #5d6471;
      font-size: 0.82rem;
      font-weight: 700;
      text-transform: uppercase;
    }

    .suit-row {
      display: grid;
      grid-template-columns: repeat(13, minmax(42px, 1fr));
      gap: 10px;
    }

    .card-button {
      aspect-ratio: 5 / 7;
      border: 1px solid #c8ced8;
      border-radius: 5px;
      background: #fff;
      color: #1c2430;
      cursor: pointer;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      font: inherit;
      min-width: 0;
    }

    .card-button.red {
      color: #b42432;
    }

    .card-button.selected {
      border-color: #1d5f99;
      box-shadow: inset 0 0 0 2px #1d5f99;
      background: #eaf3fb;
    }

    .card-button.highlighted {
      border-color: #d97706;
      box-shadow: inset 0 0 0 2px #d97706;
      background: #fff4d6;
    }

    .card-button:disabled {
      cursor: not-allowed;
      opacity: 0.3;
    }

    .card-button span {
      font-size: clamp(0.85rem, 1.6vw, 1.1rem);
      font-weight: 800;
    }

    .card-button small {
      font-size: 1.5rem;
    }

    @media (max-width: 820px) {
      .suit-row {
        grid-template-columns: repeat(13, minmax(28px, 1fr));
        gap: 4px;
      }
    }
  `],
})

export class CardSelectorComponent {
  @Input({ required: true }) selected: Card[] = [];
  @Input() maxSelected = 6;
  @Input() highlightedCardCode?: string;
  @Output() selectedChange = new EventEmitter<Card[]>();

  readonly ranks = ranks;
  readonly suits = suits;

  makeCard(rank: string, suit: Card['suit'], value: number, suitCode: string): Card {
    return { rank, suit, value, code: `${rank}${suitCode}` };
  }

  isSelected(card: Card): boolean {
    return this.selected.some((selected) => selected.code === card.code);
  }

  isHighlighted(card: Card): boolean {
    return this.highlightedCardCode === card.code;
  }

  toggle(card: Card): void {
    if (this.isSelected(card)) {
      this.selectedChange.emit(this.selected.filter((selected) => selected.code !== card.code));
      return;
    }
    if (this.selected.length < this.maxSelected) {
      this.selectedChange.emit([...this.selected, card]);
    }
  }
}
