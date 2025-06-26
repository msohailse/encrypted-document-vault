import { Component, OnInit, OnDestroy } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterOutlet, Router, RouterModule } from '@angular/router';
import { SocketService } from '../socket-service';
import { CookiesService } from '../core/cookies.service';
import { AllSharedLinks } from '../all-shared-links/all-shared-links';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet, CommonModule, RouterModule],
  templateUrl: './app.html',
  styleUrl: './app.scss'
})
export class App implements OnInit, OnDestroy {
  protected title = 'encrypted-document-vault-frontend';
  
  // Create an instance of AllSharedLinks component
  private allSharedLinksInstance: AllSharedLinks;
  
  private handleAddingEyeBound = this.handleAddingEye.bind(this);
  private handleRemovingEyeBound = this.handleRemovingEye.bind(this);
  
  constructor(
    private router: Router,
    private socketService: SocketService,
    protected cookiesService: CookiesService
  ) {
    // Create instance of AllSharedLinks component
    this.allSharedLinksInstance = new AllSharedLinks(
      null as any, // HttpClient will be injected by Angular
      this.cookiesService,
      null as any, // ChangeDetectorRef will be injected by Angular
      this.socketService
    );
  }

  ngOnInit() {
    // Check login status on component initialization
    this.socketService.connectAndListenToSocket();
    
    // Add global socket listeners for eye tracking events
    this.socketService.socketEmitter.on('add-eye', this.handleAddingEyeBound);
    this.socketService.socketEmitter.on('remove-eye', this.handleRemovingEyeBound);
    
    console.log(this.isLoggedIn(), 'isLoggedIn')
  }

  ngOnDestroy() {
    // Remove global socket listeners
    this.socketService.socketEmitter.off('add-eye', this.handleAddingEyeBound);
    this.socketService.socketEmitter.off('remove-eye', this.handleRemovingEyeBound);
  }

  // Global handlers for eye tracking events - delegate to AllSharedLinks instance
  handleAddingEye(data: { allowed: boolean; fingerprint: string; shareId: string; ip: string; hasVisited: boolean }) {
    console.log('Global add-eye event received:', data);
    this.allSharedLinksInstance.handleAddingEye(data);
  }

  handleRemovingEye(data: { shareId: string; fingerprint: string; ip: string }) {
    console.log('Global remove-eye event received:', data); 
    this.allSharedLinksInstance.handleRemovingEye(data);
  }

  isLoggedIn() {
    const userId = this.cookiesService.getCookie('userId');
    return !!userId
  }

  logout() {
    this.cookiesService.logout();
  }

  navigate(path: string) {
    this.router.navigate([path]);
  }
}


