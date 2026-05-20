import { Component } from '@angular/core';
import { JsonPipe } from '@angular/common';
import { FormsModule } from '@angular/forms';

import { Card } from '../core/models/card';
import { ScoreResult } from '../core/models/analysis';
import { AnalysisService } from '../core/services/analysis.service';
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
          <input type="checkbox" [(ngModel)]="isCrib">
          Crib scoring
        </label>
      </div>

      <app-card-selector
        [(selected)]="selectedCards"
        [maxSelected]="5"
        [highlightedCardCode]="cutCardCode"
      />

      <div class="actions">
        <span>{{ selectedCards.length }} / 5 selected</span>
        <button type="button" class="secondary" (click)="clear()" [disabled]="selectedCards.length === 0 || loading">
          Clear
        </button>
        <button type="button" (click)="submit()" [disabled]="selectedCards.length !== 5 || loading">
          Score
        </button>
      </div>

      @if (result) {
        <pre>{{ result | json }}</pre>
      }
    </section>
  `,
})
export class ScoreHandComponent {
  selectedCards: Card[] = [];
  isCrib = false;
  loading = false;
  result?: ScoreResult;

  constructor(private readonly analysis: AnalysisService) {}

  get cutCardCode(): string | undefined {
    return this.selectedCards.length === 5 ? this.selectedCards[4].code : undefined;
  }

  clear(): void {
    this.selectedCards = [];
    this.result = undefined;
  }

  submit(): void {
    const [first, second, third, fourth, cut] = this.selectedCards;
    this.loading = true;
    this.analysis.scoreHand({
      cards: [first, second, third, fourth],
      cut,
      isCrib: this.isCrib,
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
