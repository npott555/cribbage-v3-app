import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { tap } from 'rxjs';

import { DEFAULT_GAME_VARIANT, GAME_VARIANT_OPTIONS, GameVariantOption } from '../models/game-variant';

const STORAGE_KEY = 'cribbage-game-variant';

@Injectable({ providedIn: 'root' })
export class GameVariantService {
  private selectedId = this.readInitialVariant();
  private options = GAME_VARIANT_OPTIONS;

  constructor(private readonly http: HttpClient) {}

  get selected(): string {
    return this.selectedId;
  }

  get all(): GameVariantOption[] {
    return this.options;
  }

  get selectedOption(): GameVariantOption {
    // search options list for string id else first item
    return this.options.find((option) => option.id === this.selectedId) ?? this.options[0];
  }

  loadVariants() {
    return this.http.get<GameVariantOption[]>('/api/game-variants').pipe(
      tap((options) => {
        if (options.length === 0) {
          return;
        }
        this.options = options;
        if (!this.options.some((option) => option.id === this.selectedId)) {
          this.setSelected(DEFAULT_GAME_VARIANT);
        }
      }),
    );
  }

  setSelected(id: string): void {
    if (!this.options.some((option) => option.id === id)) {
      return;
    }
    this.selectedId = id;
    localStorage.setItem(STORAGE_KEY, id);
  }

  private readInitialVariant(): string {
    const stored = localStorage.getItem(STORAGE_KEY);
    if (stored && GAME_VARIANT_OPTIONS.some((option) => option.id === stored)) {
      return stored;
    }
    return DEFAULT_GAME_VARIANT;
  }
}
