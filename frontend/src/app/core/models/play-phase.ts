import { Card } from './card';

export interface PlayState {
  sum: number;
  cardPile: Card[];
}

export interface RandomPlayResponse {
  playState: PlayState;
  playHand: Card[];
}

export interface PlayPhaseSubmitRequest {
  selectedCard?: Card;
  go?: boolean;
  playState: PlayState;
  playHand: Card[];
}

export interface PlayPhaseSubmitResponse {
  status: string;
  selectedCard?: string;
  message: string;
}
