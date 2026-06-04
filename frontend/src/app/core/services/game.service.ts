import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';

import { DealerCutRequest, DealerCutResponse } from '../models/game';

@Injectable({ providedIn: 'root' })
export class GameService {
  constructor(private readonly http: HttpClient) {}

  cutForDealer(request: DealerCutRequest) {
    return this.http.post<DealerCutResponse>('/api/game/dealer-cut', request);
  }
}
