import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { ChangeDetectorRef, Component, OnDestroy, OnInit } from '@angular/core';
import { CookiesService } from '../core/cookies.service';
import { environment } from '../environments/environment';
import { SocketService } from './../socket-service';

interface Visitor {
  ip: string;
  fingerprint: string;
  visitedAt: string;
}

interface File {
  _id: string;
  createdAt: string;
  name: string;
  path: string;
  updatedAt: string;
  userId: string;
}

interface SharedLink {
  _id: string;
  sharedWith: string[];
  fileIds: string[];
  link: string;
  watermark: string;
  isExpired: boolean;
  createdAt: string;
  updatedAt: string;
  visited: Visitor[] | null;
  files: File[]; // Now populated by backend
  userId: string;
  expiryTimeInMin: string;
  currentlyViewing?: Visitor[]; // Add currently viewing users
}


@Component({
  selector: 'app-all-shared-links',
  imports: [CommonModule],
  templateUrl: './all-shared-links.html',
  styleUrl: './all-shared-links.scss',
})

export class AllSharedLinks implements OnInit, OnDestroy {
  sharedLinks: SharedLink[] = [];
  loading = true;
  error: string | null = null;
  expiringLinkId: string | null = null;
  selectedLink: SharedLink | null = null;
  currentlyViewing: { [linkId: string]: Visitor[] } = {};

  // Bound handlers
  private handleLinkExpiredBound = this.handleLinkExpired.bind(this);
  private handleAddingEyeBound = this.handleAddingEye.bind(this);
  private handleShareDeletedBound = this.handleShareDeleted.bind(this);
  private handleRemovingEyeBound = this.handleRemovingEye.bind(this);

  constructor(
    private http: HttpClient,
    private cookiesService: CookiesService,
    private cdr: ChangeDetectorRef,
    private socketService: SocketService
  ) {}

  ngOnInit() {
    this.socketService.socketEmitter.on('link-expired', this.handleLinkExpiredBound);
    this.socketService.socketEmitter.on('add-eye', this.handleAddingEyeBound);
    this.socketService.socketEmitter.on('share-deleted', this.handleShareDeletedBound);
    this.socketService.socketEmitter.on('remove-eye', this.handleRemovingEyeBound);
    this.socketService.sendMessage('register', {
      userId: this.cookiesService.getCookie('userId')
    });
    this.loadSharedLinks();
  }

  ngOnDestroy() {
    this.socketService.socketEmitter.off('link-expired', this.handleLinkExpiredBound);
    this.socketService.socketEmitter.off('add-eye', this.handleAddingEyeBound);
    this.socketService.socketEmitter.off('share-deleted', this.handleShareDeletedBound);
    this.socketService.socketEmitter.off('remove-eye', this.handleRemovingEyeBound);
  }

  expireLink(linkId: string) {
    if (confirm('Are you sure you want to expire this link? This action cannot be undone.')) {
      this.expiringLinkId = linkId;
      this.cdr.detectChanges();
      this.socketService.sendMessage('expire-link', { linkId });
    }
  }

  deleteShare(shareId: string) {
    if (confirm('Are you sure you want to delete this share link? It will disappear from all visitors immediately and the link will be permanently deleted. This action cannot be undone.')) {
      this.http.delete<SharedLink[]>(`${environment.apiBaseUrl}/share/${shareId}`)
        .subscribe({
          next: (response) => {
            this.sharedLinks = response;
            this.loading = false;
            this.loadSharedLinks();
            this.cdr.detectChanges();
          },
          error: (error) => {
            console.error('Error loading shared links:', error);
            this.error = 'Failed to load shared links.';
            this.loading = false;
            this.cdr.detectChanges();
          }
        });
      this.socketService.sendMessage('delete-share', { shareId });
    }
  }

  handleLinkExpired(data: { linkId: string; success: boolean }) {
    if (data.success) {
      const link = this.sharedLinks.find(l => l._id === data.linkId);
      if (link) {
        link.isExpired = true;
        delete this.currentlyViewing[data.linkId];
        this.cdr.detectChanges();
      }
    }
    this.expiringLinkId = null;
  }

  handleShareLinkExpired(data: { linkId: string; success: boolean; visited?: Visitor[] }) {
    if (data.success) {
      const link = this.sharedLinks.find(l => l._id === data.linkId);
      if (link) {
        link.isExpired = true;
        if (data.visited) {
          link.visited = data.visited;
        }
        this.cdr.detectChanges();
      }
    }
    this.expiringLinkId = null;
  }

  handleAddingEye(data: { allowed: boolean; fingerprint: string; shareId: string; ip: string; hasVisited: boolean }) {
    console.log('add-eye event received:', data);
    if (data.allowed) {
      // Add to currently viewing
      if (!this.currentlyViewing[data.shareId]) {
        this.currentlyViewing[data.shareId] = [];
      }

      const visitor: Visitor = {
        ip: data.ip,
        fingerprint: data.fingerprint,
        visitedAt: new Date().toISOString()
      };
      
      // Check if visitor already exists in currently viewing
      const existingVisitor = this.currentlyViewing[data.shareId].find(
        v => v.ip === data.ip && v.fingerprint === data.fingerprint
      );

      if (!existingVisitor) {
        this.currentlyViewing[data.shareId].push(visitor);
      }

      // Add to visited array of the shared link
      const sharedLink = this.sharedLinks.find(link => link?._id?.toString() === data?.shareId?.toString());
      if (sharedLink) {
        if (!sharedLink.visited) {
          sharedLink.visited = [];
        }
        
        // Check if visitor already exists in visited array
        const existingVisited = sharedLink.visited.find(
          v => v.ip === data.ip && v.fingerprint === data.fingerprint
        );
        
        if (!existingVisited) {
          sharedLink.visited.push(visitor);
        }
      }
      
      this.cdr.detectChanges();
    }
  }
  
  handleRemovingEye(data: { shareId: string; fingerprint: string, ip: string }) {
    console.log('remove-eye event received:', data);
    if (this.currentlyViewing[data.shareId]) {
      const index = this.currentlyViewing[data.shareId].findIndex(v => !(v.fingerprint === data.fingerprint && v.ip === data.ip));
      if (index > -1) {
        this.currentlyViewing[data.shareId].splice(index, 1);
      }
      this.cdr.detectChanges();
    }
  }

  handleShareDeleted(data: { shareId: string; message: string }) {
    if (data.shareId) {
      this.sharedLinks = this.sharedLinks.filter(link => link._id?.toString() !== data.shareId?.toString());
      delete this.currentlyViewing[data.shareId];
      this.cdr.detectChanges();
    }
  }

  loadSharedLinks() {
    const userId = this.cookiesService.getCookie('userId') || '';
    this.http.get<SharedLink[]>(`${environment.apiBaseUrl}/share/by-user/${userId}`)
      .subscribe({
        next: (response) => {
          this.sharedLinks = response;
          this.loading = false;
          this.cdr.detectChanges();
        },
        error: (error) => {
          console.error('Error loading shared links:', error);
          this.error = 'Failed to load shared links.';
          this.loading = false;
          this.cdr.detectChanges();
        }
      });
  }

  getShareUrl(linkId: string): string {
    return `${window.location.origin}/view/${linkId}`;
  }

  copyShareUrl(linkId: string) {
    if (!linkId || linkId === 'undefined') {
      console.warn('Cannot copy: Link ID is undefined');
      return;
    }
    
    const url = this.getShareUrl(linkId);
    
    // Check if navigator.clipboard is available
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(url).then(() => {
        console.log('Share URL copied to clipboard');
      }).catch((error) => {
        console.warn('Clipboard API failed, using fallback method:', error);
        this.fallbackCopyToClipboard(url);
      });
    } else {
      // Fallback for browsers that don't support Clipboard API
      this.fallbackCopyToClipboard(url);
    }
  }

  private fallbackCopyToClipboard(text: string) {
    // Create a temporary textarea element
    const textArea = document.createElement('textarea');
    textArea.value = text;
    textArea.style.position = 'fixed';
    textArea.style.left = '-999999px';
    textArea.style.top = '-999999px';
    document.body.appendChild(textArea);
    
    // Select and copy the text
    textArea.focus();
    textArea.select();
    
    try {
      const successful = document.execCommand('copy');
      if (successful) {
        console.log('Share URL copied to clipboard (fallback method)');
      } else {
        console.warn('Fallback copy method failed');
        this.showCopyError();
      }
    } catch (err) {
      console.error('Fallback copy method failed:', err);
      this.showCopyError();
    }
    
    // Clean up
    document.body.removeChild(textArea);
  }

  private showCopyError() {
    // You can add a toast notification or alert here
    alert('Failed to copy URL to clipboard. Please copy it manually.');
  }

  getVisitorCount(link: SharedLink): number {
    return link.visited ? link.visited.length : 0;
  }

  getCurrentlyViewingCount(linkId: string): number {
    return this.currentlyViewing[linkId] ? this.currentlyViewing[linkId].length : 0;
  }

  getLastVisit(link: SharedLink): string | null {
    if (!link.visited || link.visited.length === 0) {
      return null;
    }

    const sortedVisits = link.visited.sort((a, b) =>
      new Date(b.visitedAt).getTime() - new Date(a.visitedAt).getTime()
    );

    return sortedVisits[0].visitedAt;
  }

  viewVisitors(link: SharedLink) {
    this.selectedLink = link;
  }

  closeVisitorsModal() {
    this.selectedLink = null;
  }

  viewFiles(link: SharedLink) {
    if (link.files && link.files.length > 0) {
      link.files.forEach(file => {
        const url = `${environment.apiBaseUrl}/file/${file._id}`;
        window.open(url, '_blank');
      });
    }
  }

  viewFile(fileId: string) {
    const url = `${environment.apiBaseUrl}/file/${fileId}`;
    window.open(url, '_blank');
  }
}
