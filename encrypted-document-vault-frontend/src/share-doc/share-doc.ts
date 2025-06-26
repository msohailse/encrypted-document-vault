import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { ChangeDetectorRef, Component, OnInit } from '@angular/core';
import { Router } from '@angular/router';
import { environment } from './../environments/environment';
import { CookiesService } from '../core/cookies.service';
import { FormsModule } from '@angular/forms';

@Component({
  selector: 'app-share-doc',
  imports: [CommonModule, FormsModule],
  templateUrl: './share-doc.html',
  styleUrl: './share-doc.scss'
})
export class ShareDoc implements OnInit {
  allFiles: any[] = [];
  selectedFiles: any[] = [];
  showShare: boolean = false;
  shareLink: string | null = null;
  showSharePopup: boolean = false;
  watermark: string = '';
  expiryMinutes: number = 1;
  userName: string = '';
  userEmail: string = '';
  userMessage: string = '';
  loading: boolean = false;
  deletingFileId: string | null = null;

  constructor(private router: Router, private http: HttpClient, private cdr: ChangeDetectorRef, private cookiesService: CookiesService) {
  }

  ngOnInit() {
    this.reset();
    this.getFiles();
  }

  reset() {
    this.allFiles = [];
    this.selectedFiles = [];
    this.showShare = false;
    this.shareLink = null;
    this.showSharePopup = false;
    this.watermark = '';
    this.expiryMinutes = 1;
    this.userName = '';
    this.userEmail = '';
    this.userMessage = '';
    this.loading = false;
    this.deletingFileId = null;
  }

  resetAfterShare() {
    this.selectedFiles = [];
    this.showShare = false;
    this.watermark = '';
    this.expiryMinutes = 1;
    this.userName = '';
    this.userEmail = '';
    this.userMessage = '';
    this.cdr.detectChanges();
  }

  getFiles() {
    const userId = this.cookiesService.getCookie('userId') || '';

    this.http.get<any[]>(`${environment.apiBaseUrl}/file/by-user/${userId}`)
      .subscribe({
        next: (response) => {
          this.allFiles = response;
          this.cdr.detectChanges();
        },
        error: (error) => {
          console.error('Error fetching files:', error);
        }
      });
  }

  toggleFile(file: any) {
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

  goToUpload() {
    this.router.navigate(['/upload-doc']);
  }

  getBaseName(name: string, maxLength: number = 15): string {
    if (!name) return '';
    const dotIdx = name.lastIndexOf('.');
    const base = dotIdx > 0 ? name.substring(0, dotIdx) : name;
    if (base.length > maxLength) {
      return base.substring(0, maxLength) + '...';
    }
    return base;
  }

  getExtension(name: string): string {
    if (!name) return '';
    const dotIdx = name.lastIndexOf('.');
    return dotIdx > 0 ? name.substring(dotIdx) : '';
  }

  isSelected(file: any): boolean {
    return this.selectedFiles.some(f => f.id === file.id);
  }

  onCheckboxChange(event: Event, file: any) {
    const checked = (event.target as HTMLInputElement).checked;
    if (checked) {
      if (!this.isSelected(file)) {
        this.selectedFiles.push(file);
      }
    } else {
      this.selectedFiles = this.selectedFiles.filter(f => f.id !== file.id);
    }
    console.log(this.selectedFiles, 'this.selectedFiles')
  }

  createShareLink() {
    this.loading = true;
    const fileIds = this.selectedFiles.map(f => f.id);
    const payload = {
      sharedWith: [], // No emails
      fileIds: fileIds,
      visited: [],
      watermark: this.watermark,
      userId: this.cookiesService.getCookie('userId') || '',
      link: window.location.origin + '/view/',
      expiryTimeInMin: this.expiryMinutes?.toString() || '1',
      userName: this.userName,
      userEmail: this.userEmail,
      userMessage: this.userMessage
    };
    this.http.post<any>(`${environment.apiBaseUrl}/share`, payload).subscribe({
      next: (res) => {
        this.loading = false;
        const id = res._id || res.insertedId;
        this.shareLink = window.location.origin + '/view/' + id;
        this.showSharePopup = true;
        this.closeShare();
        this.resetAfterShare();
        this.cdr.detectChanges();
      },
      error: (err) => {
        alert('Failed to create share link');
        console.error(err);
      }
    }).add(() => {
      this.loading = false;
      this.cdr.detectChanges();
    });
  }

  closeSharePopup() {
    this.showSharePopup = false;
    this.shareLink = null;
  }

  getShareMessage(): string {
    let text = `Hi, I have shared the following documents with you:\n`;
    text += this.selectedFiles?.map(f => `- ${f.name}`).join('\n');
    text += `\n\nThe link is: ${this.shareLink}`;
    if (this.userMessage) text += `\n\nMessage: ${this.userMessage}`;
    return text;
  }

  getWhatsappLink(): string {
    return this.shareLink ? `https://wa.me/?text=${encodeURIComponent(this.getShareMessage())}` : '#';
  }

  getEmailLink(): string {
    let subject = 'Shared Document Link';
    let body = this.getShareMessage();
    return this.shareLink ? `mailto:?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(body)}` : '#';
  }

  copyShareLink(input: HTMLInputElement) {
    input.select();
    document.execCommand('copy');
  }

  viewFile(fileId: string, fileName: string) {
    const url = `${environment.apiBaseUrl}/file/${fileId}`;
    window.open(url, '_blank');
  }

  deleteFile(fileId: string, fileName: string) {
    if (confirm(`Are you sure you want to delete "${fileName}"?`)) {
      this.deletingFileId = fileId;
      this.cdr.detectChanges();
      
      this.http.delete(`${environment.apiBaseUrl}/file/${fileId}`).subscribe({
        next: (response) => {
          console.log('File deleted successfully:', response);
          // Remove file from selected files if it was selected
          this.selectedFiles = this.selectedFiles.filter(f => f.id !== fileId);
          // Refresh the file list
          this.getFiles();
          this.deletingFileId = null;
          this.cdr.detectChanges();
        },
        error: (error) => {
          console.error('Error deleting file:', error);
          alert('Failed to delete file. Please try again.');
          this.deletingFileId = null;
          this.cdr.detectChanges();
        }
      });
    }
  }
}
