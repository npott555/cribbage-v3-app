import { Injectable } from '@angular/core';
import { Subject, BehaviorSubject, Observable } from 'rxjs';
import { environment } from 'environment'

@Injectable({ providedIn: 'root' })
export class WebSocketService {
  private ws: WebSocket | null = null;
  private connectionStatus = new BehaviorSubject<'disconnected' | 'connecting' | 'connected'>('disconnected');
  connectionStatus$ = this.connectionStatus.asObservable();
  private messages = new Subject<any>();
  public messages$: Observable<any> = this.messages.asObservable();

  connect(gameID: string, token: string): Promise<void> {
    return new Promise((resolve, reject) => {
      // protocol and host defined in other file
      const url = `${environment.wsBaseUrl}/api/games/${gameID}/ws?token=${encodeURIComponent(token)}`;
      this.connectionStatus.next('connecting');
      console.log('[WebSocket] Attempting connection to', url);

      try {
        this.ws = new WebSocket(url);

        this.ws.onopen = () => {
          console.log('[WebSocket] Connected to', url);
          this.connectionStatus.next('connected');
          resolve();
        };

        this.ws.onmessage = (event) => {
          console.log('[WebSocket] Received message:', event.data);
          try {
            const message = JSON.parse(event.data);
            console.log('[WebSocket] Parsed message:', message);
            this.messages.next(message);
          } catch (e) {
            console.log('[WebSocket] Received non-JSON message:', event.data);
          }
        };

        this.ws.onerror = (event) => {
          console.error('[WebSocket] Error event:', event);
          console.error('[WebSocket] Ready state:', this.ws?.readyState);
          this.connectionStatus.next('disconnected');
          reject(new Error('WebSocket connection failed'));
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
      console.warn('[WebSocket] Not connected, cannot send message');
    }
  }
}
