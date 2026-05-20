export interface Card {
  rank: string;
  suit: 'clubs' | 'diamonds' | 'hearts' | 'spades';
  value: number;
  code: string;
}
