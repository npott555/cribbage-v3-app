import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';

import { DealerCutRequest, DealerCutResponse, NewGameRequest, NewGameResponse } from '../models/game';

@Injectable({ providedIn: 'root' })
export class GameService {
  constructor(private readonly http: HttpClient) {}

  cutForDealer(request: DealerCutRequest) {
    return this.http.post<DealerCutResponse>('/api/game/dealer-cut', request);
  }
  
  newGame(request: NewGameRequest) {
    return this.http.post<NewGameResponse>('/api/game/new', request);
  }

  /*
  signalStartGame(request: StartGameRequest) {
    var id = request.game_id
    return this.http.post<StartGameResponse>('/api/game/id/dealer-select', request);
  }
  */
}
