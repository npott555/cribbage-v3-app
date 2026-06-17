import { Injectable } from '@angular/core';
import { BehaviorSubject, Observable } from 'rxjs';

@Injectable({ providedIn: 'root' })
export class WebSocketService {
  private ws: WebSocket | null = null;
  private connectionStatus = new BehaviorSubject<'disconnected' | 'connecting' | 'connected'>('disconnected');
  connectionStatus$ = this.connectionStatus.asObservable();

  connect(gameID: string, token: string): Promise<void> {
    return new Promise((resolve, reject) => {
      const protocol = window.location.protocol === 'https:' ? 'wss' : 'ws';
      const host = window.location.host;
      const url = `${protocol}://${host}/api/games/${gameID}/ws`;

      this.connectionStatus.next('connecting');
      try {
        this.ws = new WebSocket(url);

        this.ws.onopen = () => {
          console.log('[WebSocket] Connected to', url);
          this.connectionStatus.next('connected');
          // Send auth token on opened websocket
          this.ws?.send(JSON.stringify({ type: 'auth', token }));
          resolve();
        };

        this.ws.onmessage = (event) => {
          console.log('[WebSocket] Received message:', event.data);
          try {
            const message = JSON.parse(event.data);
            console.log('[WebSocket] Parsed message:', message);
          } catch (e) {
            console.log('[WebSocket] Received non-JSON message:', event.data);
          }
        };

        this.ws.onerror = (event) => {
          console.error('[WebSocket] Error:', event);
          this.connectionStatus.next('disconnected');
          reject(new Error('WebSocket error'));
        };

        this.ws.onclose = () => {
          console.log('[WebSocket] Disconnected');
          this.connectionStatus.next('disconnected');
          this.ws = null;
        };

      } catch (error) {
        console.error('[WebSocket] Failed to create connection:', error);
        this.connectionStatus.next('disconnected');
        reject(error);
      }
    });
  }
  
  isConnected(): boolean {
    return this.connectionStatus.value === 'connected';
  }

  disconnect(): void {
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
    this.connectionStatus.next('disconnected');
  }

  send(data: any): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(data));
    } else {
      console.warn('[WebSocket] Not connected; Cannot send message');
    }
  }
}
