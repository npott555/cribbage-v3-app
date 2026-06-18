import { Injectable } from '@angular/core';
import { Router } from '@angular/router';
import { BehaviorSubject, Observable } from 'rxjs';
import { WebSocketService } from './websocket.service';

// Minimal DTOs for WebSocket messages
export interface GameStateMessage {
  type: string;
  phase?: GamePhase;
  state?: any;
}

export type GamePhase = 'connected' | 'cut' | 'discard' | 'play' | 'score' | 'finished';

@Injectable({ providedIn: 'root' })
export class GameStateService {
  private currentPhase = new BehaviorSubject<GamePhase>('connected');
  private currentState = new BehaviorSubject<any>({});
  currentPhase$ = this.currentPhase.asObservable();
  currentState$ = this.currentState.asObservable();

  constructor(
    private webSocket: WebSocketService,
    private router: Router
  ) {
    this.initMsgSubscription();
  }

  private initMsgSubscription(): void {
    this.webSocket.messages$.subscribe((message: GameStateMessage) => {
      console.log('[GameStateService] Received message:', message);

      // Handle states in phase_change and state_update messages
      if (message.type === 'phase_change' || message.type === 'state_update') {
        // Update from provided state and/or phase
        if (message.state) {
          console.log('[GameStateService] Updating STATE:', message.state);
          this.currentState.next(message.state);
        }
        if (message.phase) {
          console.log('[GameStateService] Updating PHASE:', message.phase);
          this.currentPhase.next(message.phase);
          this.routeToPhase(message.phase);
        }
      }
      // Handle connected message
      if (message.type === 'connected') {
        console.log('[GameStateService] Connection established');
        this.currentPhase.next('connected');
        this.router.navigate(['/lobby']);
      }
    });
  }

  private routeToPhase(phase: GamePhase): void {
    const phaseRoutes: Record<GamePhase, string> = {
      'connected': '/lobby',
      'cut': '/cut',
      'discard': '/discard',
      'play': '/play',
      'score': '/score',
      'finished': '/game',
    };

    const route = phaseRoutes[phase];
    if (route) {
      console.log(`[GameStateService] Routing to ${route} for phase ${phase}`);
      this.router.navigate([route]);
    } else {
      console.warn(`[GameStateService] Unknown phase: ${phase}`);
    }
  }

  getCurrentPhase(): GamePhase {
    return this.currentPhase.value;
  }

  getCurrentState(): any {
    return this.currentState.value;
  }
}
