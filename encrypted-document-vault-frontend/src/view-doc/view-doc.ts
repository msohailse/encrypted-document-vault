import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { ChangeDetectorRef, Component, HostListener, OnDestroy, OnInit } from '@angular/core';
import { DomSanitizer, SafeResourceUrl } from '@angular/platform-browser';
import { ActivatedRoute } from '@angular/router';
import FingerprintJS from '@fingerprintjs/fingerprintjs';
import { environment } from './../environments/environment';
import { SocketService } from './../socket-service';
interface FileItem {
  name: string;
  uploaded: string;
  verified: boolean;
}

@Component({
  selector: 'app-view-doc',
  imports: [CommonModule],
  templateUrl: './view-doc.html',
  styleUrl: './view-doc.scss',
})
export class ViewDoc implements OnInit, OnDestroy {
  files: FileItem[] = [];
  selectedFiles: FileItem[] = [];
  showShare: boolean = false;
  doc: any = null;
  loading = true;
  error: string | null = null;
  statusMessage: string | null = null;
  shareData: any = null;
  private INSPECT_BLOCK_ENABLED = environment.inspectBlockEnabled ?? true;
  shareId: string | null = null;
  private previewUrlCache: { [key: string]: SafeResourceUrl } = {};

  private handleAllowedOrNotBound = this.handleAllowedOrNot.bind(this);
  private handleShareLinkExpiredBound = this.handleShareLinkExpired.bind(this);
  private handleShareDeletedBound = this.handleShareDeleted.bind(this);

  constructor(private socketService: SocketService,
    private cdr: ChangeDetectorRef,
    private http: HttpClient,
    private route: ActivatedRoute,
    private sanitizer: DomSanitizer) { }

  ngOnInit() {
    this.shareId = '';
    this.socketService.socketEmitter.on('share-link-expired', this.handleShareLinkExpiredBound);
    this.socketService.socketEmitter.on('is-allowed-to-access', this.handleAllowedOrNotBound);
    this.socketService.socketEmitter.on('share-deleted', this.handleShareDeletedBound);
    this.route.paramMap.subscribe((params) => {
      const id = params.get('id');
      if (id) {
        const trimmedId = id.trim();
        this.shareId = trimmedId;
        this.getBrowserFingerprint().then(async (fingerprint) => {
          localStorage.setItem('fingerprint', fingerprint);
          const ip = await this.getClientIP();
          localStorage.setItem('clientIP', ip);
          this.socketService.sendMessage('check-if-is-allowed-to-access', {
            expiry: this.shareData?.share?.ExpiryTimeInMin || '1',
            shareId: this.shareId,
            fingerprint,
            ip
          });
          
          // Show status message after 7 seconds
          setTimeout(() => {
            if (this.loading) {
              this.statusMessage = 'It\'s taking longer than expected. Let me try another way to load your documents...';
              this.cdr.detectChanges();
            }
          }, 7000);

          setTimeout(() => {
            if (this.loading) {
              this.statusMessage = 'Still working on it...';
              this.cdr.detectChanges();
            }
          }, 10000);

          setTimeout(() => {
            if (this.loading) {
              this.statusMessage = 'Still Trying...';
              this.cdr.detectChanges();
            }
          }, 15000);
          
          
          // Add timeout to prevent infinite loading
          setTimeout(() => {
            if (this.loading) {
              console.warn('Socket response timeout - directly fetching share data...');
              // Directly fetch the share data instead of waiting for socket response
              if (this.shareId) {
                const fingerprint = localStorage.getItem('fingerprint');
                const ip = localStorage.getItem('clientIP');
                this.fetchShareData(this.shareId, fingerprint || undefined, ip || undefined);
              }
            }
          }, 40000); // 40 second timeout
        });
      } else {
        this.error = 'No ID provided.';
        this.loading = false;
      }
    });
    if (this.INSPECT_BLOCK_ENABLED) {
      document.addEventListener('contextmenu', this.preventContextMenu);
      document.addEventListener('keydown', this.preventDevToolsShortcuts);
    }
    window.addEventListener('beforeunload', this.handleBeforeUnload);
  }

  ngOnDestroy() {
    if (this.INSPECT_BLOCK_ENABLED) {
      document.removeEventListener('contextmenu', this.preventContextMenu);
      document.removeEventListener('keydown', this.preventDevToolsShortcuts);
    }
    if (this.shareId) {
      this.socketService.sendMessage('remove-eye', {
        shareId: this.shareId,
        fingerprint: localStorage.getItem('fingerprint'),
        ip: localStorage.getItem('clientIP')
      });
    }

    // Remove socket event listeners
    this.socketService.socketEmitter.off('share-link-expired', this.handleShareLinkExpiredBound);
    this.socketService.socketEmitter.off('is-allowed-to-access', this.handleAllowedOrNotBound);
    this.socketService.socketEmitter.off('share-deleted', this.handleShareDeletedBound);


    this.shareId = null;
    this.previewUrlCache = {};
    window.removeEventListener('beforeunload', this.handleBeforeUnload);
  }

  preventContextMenu = (event: Event) => {
    event.preventDefault();
  };

  preventDevToolsShortcuts = (event: KeyboardEvent) => {
    if (
      event.key === 'F12' ||
      (event.ctrlKey &&
        event.shiftKey &&
        ['I', 'J', 'C'].includes(event.key.toUpperCase())) ||
      (event.ctrlKey && event.key.toUpperCase() === 'U') ||
      event.key === 'PrintScreen'
    ) {
      event.preventDefault();
      event.stopPropagation();
      return false;
    }
    return true;
  };

  async fetchShareData(id: string, fingerprint?: string, ip?: string) {
    const params: any = {};
    if (fingerprint) params.fingerprint = fingerprint;
    if (ip) params.ip = ip;
    
    this.http
      .get<any>(`${environment.apiBaseUrl}/share/${id}`, { params })
      .subscribe({
        next: (data) => {
          this.shareData = data;
          this.loading = false;
          this.statusMessage = null;
          this.sendFingerprintWithShareLink();
          this.cdr.detectChanges();
        },
        error: (err) => {
          this.error = err?.error?.error || 'Document not found or link expired.';
          this.loading = false;
          this.statusMessage = null;
          console.error(err);
          this.cdr.detectChanges();
        },
      });
  }

  displayPreviewUrl(
    base64Content: string,
    fileName: string
  ): SafeResourceUrl | null {
    if (!fileName || !base64Content) {
      console.warn('Missing fileName or base64Content:', { fileName, hasContent: !!base64Content });
      return null;
    }

    // Create cache key
    const cacheKey = `${fileName}_${base64Content.substring(0, 50)}`;

    // Return cached result if available
    if (this.previewUrlCache[cacheKey]) {
      return this.previewUrlCache[cacheKey];
    }

    const ext = fileName.split('.').pop()?.toLowerCase() || '';
    let dataUrl: string;

    try {
      if (this.isImage(fileName)) {
        const mime = ext === 'jpg' ? 'jpeg' : ext;
        dataUrl = `data:image/${mime};base64,${base64Content}`;
        const safeUrl = this.sanitizer.bypassSecurityTrustResourceUrl(dataUrl);
        // Cache the result
        this.previewUrlCache[cacheKey] = safeUrl;
        return safeUrl;
      } else if (ext === 'pdf') {
        // PDFs are handled by download, not preview
        return null;
      } else {
        console.warn('Unsupported file type:', ext);
        return null;
      }
    } catch (error) {
      console.error('Error creating preview URL:', error);
      return null;
    }
  }

  onImageError(event: Event) {
    const target = event.target as HTMLImageElement;
    target.src = 'placeholder.jpg'; // fallback image
  }

  onPdfLoad(event: Event) {
    console.log('PDF loaded successfully');
  }

  onPdfError(event: Event, fileName: string) {
    console.error('PDF failed to load:', fileName, event);
  }

  downloadPdf(base64Content: string, fileName: string) {
    try {
      const byteCharacters = atob(base64Content);
      const byteNumbers = new Array(byteCharacters.length);
      for (let i = 0; i < byteCharacters.length; i++) {
        byteNumbers[i] = byteCharacters.charCodeAt(i);
      }
      const byteArray = new Uint8Array(byteNumbers);
      const blob = new Blob([byteArray], { type: 'application/pdf' });

      const link = document.createElement('a');
      link.href = window.URL.createObjectURL(blob);
      link.download = fileName;
      link.click();
      window.URL.revokeObjectURL(link.href);
    } catch (error) {
      console.error('Error downloading PDF:', error);
      alert('Failed to download PDF. Please try again.');
    }
  }

  isImage(fileName: string): boolean {
    if (!fileName) return false;
    return !!fileName.match(/\.(jpg|jpeg|png|gif|webp)$/i);
  }

  toggleFile(file: FileItem) {
    const idx = this.selectedFiles.indexOf(file);
    if (idx > -1) {
      this.selectedFiles.splice(idx, 1);
    } else {
      this.selectedFiles.push(file);
    }
  }

  openShare() {
    this.showShare = true;
  }

  closeShare() {
    this.showShare = false;
  }

  @HostListener('document:contextmenu', ['$event'])
  onRightClick(event: MouseEvent) {
    if (this.INSPECT_BLOCK_ENABLED) {
      event.preventDefault();
    }
  }

  @HostListener('document:keydown', ['$event'])
  onKeydown(event: KeyboardEvent) {
    if (this.INSPECT_BLOCK_ENABLED && (
      event.key === 'F12' ||
      (event.ctrlKey &&
        event.shiftKey &&
        ['I', 'J', 'C'].includes(event.key.toUpperCase()))
    )) {
      event.preventDefault();
      alert('Opening Developer Tools is disabled on this page.');
      return false;
    }
    return true;
  }

  async getBrowserFingerprint() {
    let browserFingerprint = localStorage.getItem('browserFingerprint');
    if (browserFingerprint) {
      return browserFingerprint;
    }
    const fp = await FingerprintJS.load();
    const result = await fp.get();
    browserFingerprint = result.visitorId;
    localStorage.setItem('browserFingerprint', browserFingerprint);
    return browserFingerprint;
  }

  async getClientIP(): Promise<string> {
    try {
      const response = await fetch('https://api.ipify.org?format=json');
      const data = await response.json();
      return data.ip;
    } catch (error) {
      console.warn('Failed to get IP address:', error);
      return 'unknown';
    }
  }

  async sendFingerprintWithShareLink() {
    const ip = await this.getClientIP();
    // start the viewing routing
    this.socketService.sendMessage('share-link-access', {
      expiry: this.shareData?.share?.ExpiryTimeInMin || '1',
      shareId: this.shareId,
      fingerprint: localStorage.getItem('fingerprint'),
      ip: ip
    });
  }

  handleAllowedOrNot(data: { allowed: boolean, shareId: string; fingerprint: string; ip: string }) {
    const myFingerprint = localStorage.getItem('fingerprint');
    const myIP = localStorage.getItem('clientIP');
    
    // Check if shareId matches and either fingerprint OR IP matches (OR condition)
    if (data.shareId === this.shareId &&
      (data.fingerprint === myFingerprint || data.ip === myIP)) {
      if (!data.allowed) {
        // Destroy the document and prevent further access
        this.shareData = null;
        this.error = 'This share link has expired.';
        this.loading = false;
        this.statusMessage = null;
        this.cdr.detectChanges();
      } else {
        this.fetchShareData(this.shareId);
      }
    } else {
      // If conditions don't match, still set loading to false to prevent infinite loading
      console.warn('Socket event received but conditions did not match:', {
        receivedShareId: data.shareId,
        currentShareId: this.shareId,
        receivedFingerprint: data.fingerprint,
        myFingerprint: myFingerprint,
        receivedIP: data.ip,
        myIP: myIP
      });
      this.error = 'Access verification failed.';
      this.loading = false;
      this.statusMessage = null;
      this.cdr.detectChanges();
    }
  }


  handleShareLinkExpired(data: { allowed: boolean, shareId: string; fingerprint: string; ip: string }) {
    const myFingerprint = localStorage.getItem('fingerprint');
    const myIP = localStorage.getItem('clientIP');
    console.log(myIP, 'myIP')
    // Check if shareId matches and either fingerprint OR IP matches (OR condition)
    if (data.shareId === this.shareId &&
      (data.fingerprint === myFingerprint || data.ip === myIP)) {
      // Destroy the document and prevent further access
      this.shareData = null;
      this.error = 'This share link has expired.';
      this.loading = false;
      this.statusMessage = null;
      this.cdr.detectChanges();
    }
  }

  handleShareDeleted(data: { shareId: string; message: string }) {
    console.info('share-deleted', data);
    // Check if the deleted share matches the current viewer's share
    if (data.shareId?.toString() === this.shareId?.toString()) {
      // Destroy the document and prevent further access
      this.shareData = null;
      this.error = data.message || 'This share link has been deleted.';
      this.loading = false;
      this.statusMessage = null;
      this.cdr.detectChanges();
    }
  }

  handleBeforeUnload = (event: BeforeUnloadEvent) => {
    if (this.shareId) {
      this.socketService.sendMessage('leave-share', {
        shareId: this.shareId,
        fingerprint: localStorage.getItem('fingerprint'),
        ip: localStorage.getItem('clientIP')
      });
    }
  };
}
