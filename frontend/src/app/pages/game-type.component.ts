import { Component, OnInit } from '@angular/core';
import { FormsModule } from '@angular/forms';

import { GameVariantOption } from '../core/models/game-variant';
import { GameVariantService } from '../core/services/game-variant.service';

@Component({
  selector: 'app-game-type',
  standalone: true,
  imports: [FormsModule],
  template: `
    <section class="page-panel">
      <div class="page-heading">
        <div>
          <p class="eyebrow">Global scoring settings</p>
          <h1>Game Type</h1>
        </div>
      </div>

      <div class="variant-textbox" role="group" aria-label="Game type">
        <div class="variant-row variant-header">
          <span>Name</span>
          <span>Description</span>
          <span>Choice</span>
        </div>
        @for (option of options; track option.id) {
          <label class="variant-row">
            <span>{{ option.label }}</span>
            <span>{{ option.description }}</span>
            <span>
              <input
                type="radio"
                name="gameVariant"
                [value]="option.id"
                [(ngModel)]="selected"
                (ngModelChange)="select($event)"
              >
            </span>
          </label>
        }
      </div>
    </section>
  `,
})
export class GameTypeComponent implements OnInit {
  options: GameVariantOption[] = this.gameVariants.all;
  selected = this.gameVariants.selected;

  constructor(private readonly gameVariants: GameVariantService) {}

  ngOnInit(): void {
    this.gameVariants.loadVariants().subscribe({
      next: () => {
        this.options = this.gameVariants.all;
        this.selected = this.gameVariants.selected;
      },
      error: () => {},
    });
  }

  select(id: string): void {
    this.gameVariants.setSelected(id);
    this.selected = this.gameVariants.selected;
  }
}
