export interface GameVariantOption {
  id: string;
  label: string;
  description: string;
  dealToPlayers: number;
  discardFromPlayers: number;
  handSize: number;
}

export const DEFAULT_GAME_VARIANT = 'standard';

export const GAME_VARIANT_OPTIONS: GameVariantOption[] = [
  { id: 'standard', label: 'Standard Cribbage', description: '121 points, deal 6, discard 2, hand of 4.', dealToPlayers: 6, discardFromPlayers: 2, handSize: 4 },
  { id: '5-card', label: '5-Card Cribbage', description: '61 points, deal 5, discard 2, one pile per play.', dealToPlayers: 5, discardFromPlayers: 2, handSize: 3 },
  { id: '7-card', label: '7-Card Cribbage', description: '181 points, deal 7, discard 2, hand of 5.', dealToPlayers: 7, discardFromPlayers: 2, handSize: 5 },
  { id: '9-card', label: '9-Card Cribbage', description: '363 points, deal 9, discard 3, hand of 6.', dealToPlayers: 9, discardFromPlayers: 3, handSize: 6 },
  { id: '3-player-5', label: '3 Player (5-Card)', description: '121 points, deal 5, discard 1, one card dealt to crib.', dealToPlayers: 5, discardFromPlayers: 1, handSize: 4 },
  { id: '3-player-6', label: '3 Player (6-Card)', description: '121 points, deal 6, discard 2, dealer burns 2 from crib.', dealToPlayers: 6, discardFromPlayers: 2, handSize: 4 },
  { id: '4-player', label: '4 Player', description: '121 points, deal 5, discard 1.', dealToPlayers: 5, discardFromPlayers: 1, handSize: 4 },
  { id: '5-player', label: '5 Player', description: '121 points, deal 5, discard 1, dealer burns 1 from crib.', dealToPlayers: 5, discardFromPlayers: 1, handSize: 4 },
  { id: '6-player', label: '6 Player', description: '121 points, deal 5, discard 1, dealer burns 2 from crib.', dealToPlayers: 5, discardFromPlayers: 1, handSize: 4 },
  { id: 'no-discard', label: 'Random Cribbage', description: '121 points, deal 4, no player discard, crib is dealt.', dealToPlayers: 4, discardFromPlayers: 0, handSize: 4 },
  { id: 'shotgun', label: 'Shotgun Cribbage', description: '31 points, deal 4, no crib, show scoring skipped.', dealToPlayers: 4, discardFromPlayers: 0, handSize: 4 },
  { id: 'solo-1', label: 'Solitaire Cribbage #1', description: 'Score 2 hands and 1 crib (sequential discard).', dealToPlayers: 6, discardFromPlayers: 2, handSize: 4 },
  { id: 'solo-2', label: 'Solitaire Cribbage #2', description: 'Score 1 hand and 1 crib, reusing starter card.', dealToPlayers: 6, discardFromPlayers: 2, handSize: 4 },
  //{ id: 'solo-3', label: 'Solitaire Cribbage #3', description: 'Score 2 hands and 1 crib (perfect information).' },
  { id: '8-card', label: '8-Card Cribbage', description: '121 points, deal 8, discard 2, burn 2, hand of 4.', dealToPlayers: 8, discardFromPlayers: 2, handSize: 4 },
  { id: '41', label: 'Cribbage 41', description: '121 points, standard show scoring with play pile limit of 41.', dealToPlayers: 6, discardFromPlayers: 2, handSize: 4 },
  { id: '10-card-1', label: '10-Card Cribbage #1', description: 'Deal 10, discard 2, keep two hands of 4.', dealToPlayers: 10, discardFromPlayers: 2, handSize: 4 },
  { id: '10-card-2', label: '10-Card Cribbage #2', description: 'Play two hands of 4, show two hands of 4.', dealToPlayers: 10, discardFromPlayers: 2, handSize: 4 },
  { id: '10-card-3', label: '10-Card Cribbage #3', description: 'Play 8 cards, show two hands of 4.', dealToPlayers: 10, discardFromPlayers: 2, handSize: 4 },
  { id: 'canadian', label: 'Canadian Doubles', description: 'Four-player 10-card variant.', dealToPlayers: 10, discardFromPlayers: 1, handSize: 4 },
  { id: '2-team-2', label: 'Doubles Cribbage', description: 'Two teams of two, using 4-player deal and discard rules.', dealToPlayers: 5, discardFromPlayers: 1, handSize: 4 },
  { id: '2-team-3', label: 'Two Teams (6 Player)', description: 'Two teams of three, 181 points.', dealToPlayers: 5, discardFromPlayers: 1, handSize: 4 },
  { id: '3-team-2', label: 'Three Teams (6 Player)', description: 'Three teams of two, 181 points.', dealToPlayers: 5, discardFromPlayers: 1, handSize: 4 },
  { id: '3-team-3', label: 'Three Teams (9 Player)', description: 'Three teams of three, 363 points.', dealToPlayers: 5, discardFromPlayers: 1, handSize: 4 },
  { id: 'noddy', label: 'Noddy', description: '31 points, deal 3, no crib, noddy scoring.', dealToPlayers: 3, discardFromPlayers: 0, handSize: 3 },
  { id: 'noddy-4', label: '4-Card Noddy', description: '61 points, deal 4, noddy scoring without 25/31 show sums.', dealToPlayers: 4, discardFromPlayers: 0, handSize: 4 },
  { id: 'noddy-5', label: '5-Card Noddy', description: '61 points, deal 5, burn 2, noddy scoring.', dealToPlayers: 5, discardFromPlayers: 0, handSize: 3 },
  { id: 'noddy-crib', label: 'Noddy with Crib', description: '61 points, deal 5, discard 2, noddy scoring with crib.', dealToPlayers: 5, discardFromPlayers: 2, handSize: 3 },
  { id: 'costly-colours', label: 'Costly Colours', description: 'Three-card cousin game with colour, jack, deuce, and sum scoring.', dealToPlayers: 3, discardFromPlayers: 0, handSize: 3 },
  { id: 'cheating', label: 'Cheating Computer', description: 'Standard cribbage variant for computer-player experiments.', dealToPlayers: 6, discardFromPlayers: 2, handSize: 4 },
];
