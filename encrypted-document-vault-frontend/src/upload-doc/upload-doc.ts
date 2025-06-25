import { Component, ChangeDetectorRef } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { environment } from './../environments/environment';
import { CookiesService } from '../core/cookies.service';

interface UploadForm {
  file: File | null;
  name: string;
  description: string;
  type: string;
  number: string;
  issueDate: string;
  expiryDate: string;
}

@Component({
  selector: 'app-upload-doc',
  imports: [CommonModule, FormsModule],
  templateUrl: './upload-doc.html',
  styleUrl: './upload-doc.scss'
})
export class UploadDoc {
  fileName: string | null = null;
  previewUrl: string | ArrayBuffer | null = null;
  form: UploadForm = {
    file: null,
    name: '',
    description: '',
    type: '',
    number: '',
    issueDate: '',
    expiryDate: ''
  };
  message: string = '';
  showToast = false;

  constructor(
    private http: HttpClient, 
    private cookiesService: CookiesService,
    private cdr: ChangeDetectorRef
  ) {
  }

  onFileChange(event: Event) {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files.length > 0) {
      const file = input.files[0];
      
      // Check if file type is allowed
      const allowedTypes = ['image/jpeg', 'image/jpg', 'image/png', 'image/gif', 'image/webp', 'application/pdf'];
      if (!allowedTypes.includes(file.type)) {
        alert('Only images (JPG, PNG, GIF, WebP) and PDF files are allowed.');
        input.value = ''; // Clear the input
        return;
      }
      
      this.form.file = file;
      this.fileName = file.name;

      // Create a preview
      if (file.type.startsWith('image/')) {
        const reader = new FileReader();
        reader.onload = () => {
          this.previewUrl = reader.result;
        };
        reader.readAsDataURL(file);
      } else {
        this.previewUrl = null; 
      }

    } else {
      this.form.file = null;
      this.fileName = null;
      this.previewUrl = null;
    }
  }

  reset() {
    // Clear form
    this.form = {
      file: null,
      name: '',
      description: '',
      type: '',
      number: '',
      issueDate: '',
      expiryDate: ''
    };
    this.fileName = null;
    this.previewUrl = null;
  }

  onSubmit() {
    if (!this.form.file) {
      console.error('No file selected');
      return;
    }
    const formData = new FormData();
    formData.append('userID', this.cookiesService.getCookie('userId') || '');
    formData.append('file', this.form.file);
    this.http.post<any>(`${environment.apiBaseUrl}/file/upload`, formData).subscribe({
      next: (response) => {
        console.log('Upload response:', response);
        this.message = response.message || 'File Uploaded successfully';
        this.showToast = true;
        console.log('Message set to:', this.message);
        console.log('Show toast set to:', this.showToast);
        
        // Force change detection
        this.cdr.detectChanges();
        
        // Auto-hide toast after 3 seconds
        setTimeout(() => {
          this.showToast = false;
          this.cdr.detectChanges();
        }, 3000);

        // Clear form and preview
        this.reset();
      },
      error: (error) => {
        console.error('Upload failed:', error);
        this.message = 'Upload failed';
        this.showToast = true;
        this.cdr.detectChanges();
      }
    });
  }
}
