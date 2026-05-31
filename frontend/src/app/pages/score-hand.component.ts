import { Component } from '@angular/core';
import { JsonPipe } from '@angular/common';
import { FormsModule } from '@angular/forms';

import { Card, formatCard } from '../core/models/card';
import { ScoreResult } from '../core/models/analysis';
import { AnalysisService } from '../core/services/analysis.service';
import { GameVariantService } from '../core/services/game-variant.service';
import { CardSelectorComponent } from '../shared/card-selector/card-selector.component';

@Component({
  selector: 'app-score-hand',
  standalone: true,
  imports: [CardSelectorComponent, FormsModule, JsonPipe],
  template: `
    <section class="page-panel">
      <div class="page-heading">
        <div>
          <p class="eyebrow">Select 4 cards and the Starter</p>
          <h1>Score Hand</h1>
        </div>
        <label class="toggle">
          <input type="checkbox" [(ngModel)]="isCrib" (ngModelChange)="clearResult()">
          Crib scoring
        </label>
      </div>

      <app-card-selector
        [selected]="selectedCards"
        (selectedChange)="updateSelectedCards($event)"
        [maxSelected]="5"
        [highlightedCardCode]="cutCardCode"
      />

      <div class="actions">
        <span>{{ selectedCards.length }} / 5 selected</span>
        <button type="button" class="secondary" (click)="clear()" [disabled]="selectedCards.length === 0 || loading">
          Clear
        </button>
        <button type="button" (click)="showScore()" [disabled]="selectedCards.length !== 5 || loading">
          Score
        </button>
        <button type="button" (click)="submit()" [disabled]="selectedCards.length !== 5 || loading">
          JSON
        </button>
      </div>

      @if (result && viewMode === 'score') {
        <table class="score-summary">
          <tbody>
            <tr>
              <th>Hand</th>
              <td>
                @for (card of result.cards; track card.code) {
                  <span class="card-text" [class.red]="isRed(card)">{{ formatCard(card) }}</span>
                }
                <span>(</span><span class="card-text cut-card" [class.red]="isRed(result.cut)">{{ formatCard(result.cut) }}</span><span>)</span>
              </td>
            </tr>
            <tr>
              <th>Points</th>
              <td>{{ result.total }}</td>
            </tr>
            <tr>
              <th>Notes</th>
              <td>
                <ul>
                  @for (note of notes; track $index) {
                    <li>{{ note }}</li>
                  }
                </ul>
              </td>
            </tr>
          </tbody>
        </table>
      } @else if (result) {
        <pre>{{ result | json }}</pre>
      }
    </section>
  `,
})
export class ScoreHandComponent {
  selectedCards: Card[] = [];
  isCrib = false;
  loading = false;
  viewMode: 'json' | 'score' = 'json';
  result?: ScoreResult;

  constructor(
    private readonly analysis: AnalysisService,
    private readonly gameVariants: GameVariantService,
  ) {}

  get cutCardCode(): string | undefined {
    return this.selectedCards.length === 5 ? this.selectedCards[4].code : undefined;
  }

  clear(): void {
    this.selectedCards = [];
    this.clearResult();
  }

  clearResult(): void {
    this.result = undefined;
    this.viewMode = 'json';
  }

  updateSelectedCards(cards: Card[]): void {
    this.selectedCards = cards;
    this.clearResult();
  }

  showScore(): void {
    this.score('score');
  }

  submit(): void {
    this.score('json');
  }

  formatCard(card: Card): string {
    return formatCard(card);
  }

  isRed(card: Card): boolean {
    return card.suit === 'hearts' || card.suit === 'diamonds';
  }

  get notes(): string[] {
    return this.result?.notes?.filter((note) => note.trim().length > 0) ?? [];
  }

  private score(viewMode: 'json' | 'score'): void {
    const [first, second, third, fourth, cut] = this.selectedCards;
    this.loading = true;
    this.viewMode = viewMode;
    this.analysis.scoreHand({
      cards: [first, second, third, fourth],
      cut,
      isCrib: this.isCrib,
      gameVariant: this.gameVariants.selected,
    }).subscribe({
      next: (result) => {
        this.result = result;
        this.loading = false;
      },
      error: (error) => {
        this.result = error.error;
        this.loading = false;
      },
    });
  }
}
