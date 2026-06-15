import { Card } from './card';

export interface NewGameRequest {
  gameVariant: string;
  seed?: number;
}

export interface NewGameResponse {
  gameId: string;
  status: string;
  seed: number;
}

export interface DealerCutRequest {
  selectedIndex: number;
}

export interface DealerCutResponse {
  status: string;
  humanIndex: number;
  comIndex: number;
  humanCard: Card;
  comCard: Card;
  dealer: 'human' | 'computer';
  message: string;
}
