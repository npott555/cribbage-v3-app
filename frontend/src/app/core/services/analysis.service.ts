import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';

import { DiscardRequest, EvResult, ScoreRequest, ScoreResult } from '../models/analysis';

@Injectable({ providedIn: 'root' })
export class AnalysisService {
  constructor(private readonly http: HttpClient) {}

  analyzeDiscard(request: DiscardRequest) {
    return this.http.post<EvResult>('/api/analyze/discard', request);
  }

  scoreHand(request: ScoreRequest) {
    return this.http.post<ScoreResult>('/api/analyze/score', request);
  }
}
