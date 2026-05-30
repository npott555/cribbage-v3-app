import { Card } from './card';

export interface DiscardRequest {
  cards: Card[];
  isDealer: boolean;
  strategy: string;
  gameVariant: string;
}

export interface ScoreRequest {
  cards: Card[];
  cut: Card;
  isCrib: boolean;
  gameVariant: string;
}

export interface DiscardOptionResult {
  keep: Card[];
  discard: Card[];
  expected: number;
  min: number;
  max: number;
}

export interface EvResult {
  cards: Card[];
  isDealer: boolean;
  best: DiscardOptionResult;
  options: DiscardOptionResult[];
  mock: boolean;
  description: string;
}

export interface ScoreBreakdown {
  fifteens: number;
  pairs: number;
  runs: number;
  flush: number;
  nobs: number;
  total: number;
}

export interface ScoreResult {
  cards: Card[];
  cut: Card;
  isCrib: boolean;
  breakdown: ScoreBreakdown;
  notes: string[];
  total: number;
  mock: boolean;
  description: string;
}
