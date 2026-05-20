import { Component } from '@angular/core';
import { JsonPipe } from '@angular/common';
import { FormsModule } from '@angular/forms';

import { Card } from '../core/models/card';
import { EvResult } from '../core/models/analysis';
import { AnalysisService } from '../core/services/analysis.service';
import { CardSelectorComponent } from '../shared/card-selector/card-selector.component';

@Component({
  selector: 'app-expected-value',
  standalone: true,
  imports: [CardSelectorComponent, FormsModule, JsonPipe],
  template: `
    <section class="page-panel">
      <div class="page-heading">
        <div>
          <p class="eyebrow">Select 6 cards</p>
          <h1>Discard Analysis</h1>
        </div>
        <div class="controls">
          <fieldset class="analysis-strategy">
            <legend>Analysis Method</legend>
            <label>
              <input type="radio" name="strategy" value="ev" [(ngModel)]="strategy">
              Expected Value
            </label>
            <label>
              <input type="radio" name="strategy" value="static" [(ngModel)]="strategy">
              Static Tables
            </label>
          </fieldset>
        </div>
        <label class="toggle">
          <input type="checkbox" [(ngModel)]="isDealer">
          Your crib (dealer)
        </label>
      </div>

      <app-card-selector [(selected)]="selectedCards" [maxSelected]="6" />

      <div class="actions">
        <span>{{ selectedCards.length }} / 6 selected</span>
        <button type="button" class="secondary" (click)="clear()" [disabled]="selectedCards.length === 0 || loading">
          Clear
        </button>
        <button type="button" (click)="submit()" [disabled]="selectedCards.length !== 6 || loading">
          All Possible Discards
        </button>
      </div>

      @if (result) {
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
  result?: EvResult;

  constructor(private readonly analysis: AnalysisService) {}

  clear(): void {
    this.selectedCards = [];
    this.result = undefined;
  }

  submit(): void {
    this.loading = true;
    this.analysis.analyzeDiscard({ 
      cards: this.selectedCards, 
      isDealer: this.isDealer,
      strategy: this.strategy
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
