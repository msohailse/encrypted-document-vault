import { Injectable } from '@angular/core';
import mitt, { Emitter } from 'mitt';
import { environment } from './environments/environment';

type Events = {
  'link-expired': { linkId: string; success: boolean };
  'share-link-expired': { allowed: boolean; shareId: string; fingerprint: string; ip: string };
  'add-eye': { allowed: boolean; fingerprint: string; shareId: string; ip: string; hasVisited: boolean };
  'share-deleted': { shareId: string; message: string };
  'connected': void;
  'is-allowed-to-access': { allowed: boolean; shareId: string; fingerprint: string; ip: string };
  'remove-eye': { shareId: string; fingerprint: string, ip: string };
};

@Injectable({ providedIn: 'root' })
export class SocketService {
  private socket: WebSocket | null = null;
  public socketEmitter: Emitter<Events> = mitt<Events>();
  

  connectAndListenToSocket() {
    if (this.socket) return;

    const wsUrl = environment.wsBaseUrl || 'ws://localhost:8080/ws';
    console.log('Attempting to connect to WebSocket:', wsUrl);
    
    this.socket = new WebSocket(wsUrl);

    this.socket.onopen = () => {
      console.log('WebSocket connected successfully');
      this.socket!.send(JSON.stringify({ type: 'register-client' }));
    };

    this.socket.onerror = (error) => {
      console.error('WebSocket connection error:', error);
      console.error('Make sure your backend WebSocket server is running on:', wsUrl);
    };

    this.socket.onclose = (event) => {
      console.log('WebSocket closed:', event.code, event.reason);
      this.socket = null;
      
      // Attempt to reconnect after 5 seconds if it wasn't a manual close
      if (event.code !== 1000) {
        setTimeout(() => {
          console.log('Attempting to reconnect...');
          this.connectAndListenToSocket();
        }, 5000);
      }
    };

    this.socket.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        const eventName = msg.name || msg.event;
        const eventData = msg.data || msg;
        console.log('Received message:', eventName, eventData);
        this.socketEmitter.emit(eventName, eventData);
      } catch {
        console.warn('Failed to parse WS message:', event.data);
      }
    };
  }

  sendMessage(name: string, data: any) {
    if (this.socket && this.socket.readyState === WebSocket.OPEN) {
      this.socket.send(JSON.stringify({ name, data }));
    } else {
      console.warn('WebSocket not open, message dropped:', name);
    }
    
  }

  close() {
    if (this.socket) {
      this.socket.close();
      this.socket = null;
    }
  }

  isConnected(): boolean {
    return this.socket?.readyState === WebSocket.OPEN;
  }
}
