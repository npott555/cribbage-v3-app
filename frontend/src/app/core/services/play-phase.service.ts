import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';

import {
  PlayPhaseSubmitRequest,
  PlayPhaseSubmitResponse,
  RandomPlayResponse,
} from '../models/play-phase';

@Injectable({ providedIn: 'root' })
export class PlayPhaseService {
  constructor(private readonly http: HttpClient) {}

  getRandomPlay() {
    return this.http.get<RandomPlayResponse>('/api/play-phase-test/random');
  }

  submitPlay(request: PlayPhaseSubmitRequest) {
    return this.http.post<PlayPhaseSubmitResponse>('/api/play-phase-test/play', request);
  }
}
