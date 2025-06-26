import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { ChangeDetectorRef, Component, OnDestroy, OnInit } from '@angular/core';
import { CookiesService } from '../core/cookies.service';
import { environment } from '../environments/environment';
import { SocketService } from './../socket-service';
import { UserService, Visitor } from '../core/user.service';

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
  private handleShareDeletedBound = this.handleShareDeleted.bind(this);

  constructor(
    private http: HttpClient,
    private cookiesService: CookiesService,
    private cdr: ChangeDetectorRef,
    private socketService: SocketService,
    private userService: UserService
  ) {

  }

  ngOnInit() {
    this.socketService.socketEmitter.on('link-expired', this.handleLinkExpiredBound);
    this.socketService.socketEmitter.on('share-deleted', this.handleShareDeletedBound);
    this.socketService.sendMessage('register', {
      userId: this.cookiesService.getCookie('userId')
    });
    // Subscribe to the user service for currently viewing updates
    this.userService.currentlyViewing$.subscribe(data => {
      this.currentlyViewing = data;
      
      // Update visited data in shared links
      Object.keys(data).forEach(shareId => {
        const visitors = data[shareId];
        const sharedLink = this.sharedLinks.find(link => link._id?.toString() === shareId);
        if (sharedLink) {
          if (!sharedLink.visited) {
            sharedLink.visited = [];
          }
          
          // Add new visitors to the visited array
          visitors.forEach(visitor => {
            const existingVisited = sharedLink.visited?.find(
              v => v.ip === visitor.ip && v.fingerprint === visitor.fingerprint
            );
            if (!existingVisited) {
              sharedLink.visited?.push(visitor);
            }
          });
        }
      });
      this.cdr.detectChanges();
    });
    this.loadSharedLinks();
  }

  ngOnDestroy() {
    this.socketService.socketEmitter.off('link-expired', this.handleLinkExpiredBound);
    this.socketService.socketEmitter.off('share-deleted', this.handleShareDeletedBound);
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

  handleShareDeleted(data: { shareId: string; message: string }) {
    if (data.shareId) {
      this.sharedLinks = this.sharedLinks.filter(link => link._id?.toString() !== data.shareId?.toString());
      this.userService.clearShareData(data.shareId);
      this.cdr.detectChanges();
    }
  }

  loadSharedLinks() {
    const userId = this.cookiesService.getCookie('userId') || '';
    this.http.get<SharedLink[]>(`${environment.apiBaseUrl}/share/by-user/${userId}`)
      .subscribe({
        next: (response) => {
          try {
            // Sort shared links by date with most recent on top
            this.sharedLinks = response.sort((a, b) => {
              const dateA = new Date(a.createdAt || a.updatedAt || 0);
              const dateB = new Date(b.createdAt || b.updatedAt || 0);
              return dateB.getTime() - dateA.getTime(); // Descending order (newest first)
            });
          } catch (error) {
            console.warn('Sort failed, using original order:', error);
            this.sharedLinks = response;
          }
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
    return this.userService.getCurrentlyViewingCount(linkId);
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
