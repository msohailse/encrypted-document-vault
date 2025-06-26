import { Injectable } from '@angular/core';
import { BehaviorSubject } from 'rxjs';

export interface Visitor {
  ip: string;
  fingerprint: string;
  visitedAt: string;
}

export interface CurrentlyViewingData {
  [shareId: string]: Visitor[];
}

@Injectable({
  providedIn: 'root'
})
export class UserService {
  private currentlyViewingSubject = new BehaviorSubject<CurrentlyViewingData>({});
  public currentlyViewing$ = this.currentlyViewingSubject.asObservable();

  constructor() {}

  // Add a visitor to currently viewing
  addVisitor(data: { allowed: boolean; fingerprint: string; shareId: string; ip: string; hasVisited: boolean }) {
    if (!data.allowed) return;
    
    const visitor: Visitor = {
      ip: data.ip,
      fingerprint: data.fingerprint,
      visitedAt: new Date().toISOString()
    };
    
    const current = this.currentlyViewingSubject.value;
    if (!current[data.shareId]) {
      current[data.shareId] = [];
    }
    
    // Check if visitor already exists
    const existingVisitor = current[data.shareId]?.find(
      v => v.ip === visitor.ip && v.fingerprint === visitor.fingerprint
    );

    if (!existingVisitor) {
      current[data.shareId]?.push(visitor);
      this.currentlyViewingSubject.next({ ...current });
    }
  }

  // Remove a visitor from currently viewing
  removeVisitor(shareId: string, fingerprint: string, ip: string) {
    const current = this.currentlyViewingSubject.value;
    if (current[shareId]) {
      const index = current[shareId]?.findIndex(
        v => v.fingerprint === fingerprint && v.ip === ip
      );
      if (index > -1) {
        current[shareId]?.splice(index, 1);
        this.currentlyViewingSubject.next({ ...current });
      }
    }
  }

  // Get currently viewing count for a share
  getCurrentlyViewingCount(shareId: string): number {
    const current = this.currentlyViewingSubject.value;
    return current[shareId] ? current[shareId].length : 0;
  }

  // Get all currently viewing data
  getCurrentlyViewing(): CurrentlyViewingData {
    return this.currentlyViewingSubject.value;
  }

  // Clear data for a specific share
  clearShareData(shareId: string) {
    const current = this.currentlyViewingSubject.value;
    delete current[shareId];
    this.currentlyViewingSubject.next({ ...current });
  }
} 