import { Component } from '@angular/core';
import { DecimalPipe, JsonPipe } from '@angular/common';
import { FormsModule } from '@angular/forms';

import { Card, formatCard } from '../core/models/card';
import { EvResult } from '../core/models/analysis';
import { AnalysisService } from '../core/services/analysis.service';
import { GameVariantService } from '../core/services/game-variant.service';
import { CardSelectorComponent } from '../shared/card-selector/card-selector.component';

@Component({
  selector: 'app-expected-value',
  standalone: true,
  imports: [CardSelectorComponent, FormsModule, JsonPipe, DecimalPipe],
  template: `
    <section class="page-panel">
      <div class="page-heading">
        <div>
          <p class="eyebrow">Select {{ selectCount }} cards</p>
          <h1>Discard Analysis</h1>
        </div>
        <div class="controls">
          <fieldset class="analysis-strategy">
            <legend>Analysis Method</legend>
            <label title="Only count immediate points from your discard">
              <input type="radio" name="strategy" value="ev"
              [(ngModel)]="strategy" (ngModelChange)="clearResult()">
              Half Crib (Known)
            </label>
            <label title="Use Schell's discard table to model a typical crib">
              <input type="radio" name="strategy" value="static"
              [(ngModel)]="strategy" (ngModelChange)="clearResult()">
              Full Crib (Unknown)
            </label>
          </fieldset>
        </div>
        <label class="toggle">
          <input type="checkbox" [(ngModel)]="isDealer" (ngModelChange)="clearResult()">
          Your crib (dealer)
        </label>
      </div>

      <app-card-selector
        [selected]="selectedCards"
        (selectedChange)="updateSelectedCards($event)"
        [maxSelected]="selectCount"
      />

      <div class="actions">
        <span>{{ selectedCards.length }} / {{selectCount}} selected</span>
        <button type="button" class="secondary" (click)="clear()" [disabled]="selectedCards.length === 0 || loading">
          Clear
        </button>
        <button type="button" (click)="showRecommendations()" [disabled]="selectedCards.length !== selectCount || loading">
          All Discards
        </button>
        <button type="button" (click)="submit()" [disabled]="selectedCards.length !== selectCount || loading">
          JSON
        </button>
      </div>

      @if (result && viewMode === 'summary') {
        <section class="recommendations">
          <h2>You are this round's {{ isDealer ? 'dealer' : 'pone' }}</h2>
          <table>
            <thead>
              <tr>
                <th>Keep</th>
                <th>Discard</th>
                <th>Expected</th>
                <th>Min</th>
                <th>Max</th>
              </tr>
            </thead>
            <tbody>
              @for (option of result.options; track $index) {
                <tr>
                  <td>
                    @for (card of option.keep; track card.code) {
                      <span class="card-text" [class.red]="isRed(card)">{{ formatCard(card) }}</span>
                    }
                  </td>
                  <td>
                    @for (card of option.discard; track card.code) {
                      <span class="card-text" [class.red]="isRed(card)">{{ formatCard(card) }}</span>
                    }
                  </td>
                  <td>{{ option.expected | number:'1.2-2' }}</td>
                  <td>{{ option.min }}</td>
                  <td>{{ option.max }}</td>
                </tr>
              }
            </tbody>
          </table>
        </section>
      } @else if (result) {
        <pre>{{ result | json }}</pre>
      }
    </section>
  `,
})
export class ExpectedValueComponent {
  selectedCards: Card[] = [];
  isDealer = true;
  strategy: string = 'ev';
  loading = false;
  viewMode: 'json' | 'summary' = 'json';
  result?: EvResult;

  constructor(
    private readonly analysis: AnalysisService,
    readonly gameVariants: GameVariantService,
  ) {}

  get selectCount(): number {
    return this.gameVariants.selectedOption.dealToPlayers;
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

  submit(): void {
    this.analyze('json');
  }

  showRecommendations(): void {
    this.analyze('summary');
  }

  formatCard(card: Card): string {
    return formatCard(card);
  }

  isRed(card: Card): boolean {
    return card.suit === 'hearts' || card.suit === 'diamonds';
  }

  private analyze(viewMode: 'json' | 'summary'): void {
    this.loading = true;
    this.viewMode = viewMode;
    this.analysis.analyzeDiscard({ 
      cards: this.selectedCards, 
      isDealer: this.isDealer,
      strategy: this.strategy,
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
