import { Card } from './card';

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
