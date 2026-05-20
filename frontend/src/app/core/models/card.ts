export interface Card {
  rank: string;
  suit: 'clubs' | 'diamonds' | 'hearts' | 'spades';
  value: number;
  code: string;
}

export const suitSymbols: Record<Card['suit'], string> = {
  clubs: '\u2663',
  diamonds: '\u2666',
  hearts: '\u2665',
  spades: '\u2660',
};

export function formatCard(card: Card): string {
  return `${card.rank}${suitSymbols[card.suit]}`;
}
