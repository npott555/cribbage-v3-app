import { Injectable } from '@angular/core';

import { DEFAULT_GAME_VARIANT, GAME_VARIANT_OPTIONS, GameVariantOption } from '../models/game-variant';

const STORAGE_KEY = 'cribbage-game-variant';

@Injectable({ providedIn: 'root' })
export class GameVariantService {
  private selectedId = this.readInitialVariant();

  get selected(): string {
    return this.selectedId;
  }

  get selectedOption(): GameVariantOption {
    return GAME_VARIANT_OPTIONS.find((option) => option.id === this.selectedId) ?? GAME_VARIANT_OPTIONS[0];
  }

  setSelected(id: string): void {
    if (!GAME_VARIANT_OPTIONS.some((option) => option.id === id)) {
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
