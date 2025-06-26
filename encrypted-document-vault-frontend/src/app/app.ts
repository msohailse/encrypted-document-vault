import { Component, OnInit, OnDestroy } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterOutlet, Router, RouterModule } from '@angular/router';
import { SocketService } from '../socket-service';
import { CookiesService } from '../core/cookies.service';
import { UserService, Visitor } from '../core/user.service';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet, CommonModule, RouterModule],
  templateUrl: './app.html',
  styleUrl: './app.scss'
})
export class App implements OnInit, OnDestroy {
  protected title = 'encrypted-document-vault-frontend';
  
  private handleAddingEyeBound = this.handleAddingEye.bind(this);
  private handleRemovingEyeBound = this.handleRemovingEye.bind(this);
  
  constructor(
    private router: Router,
    private socketService: SocketService,
    protected cookiesService: CookiesService,
    private userService: UserService
  ) {}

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

  // Global handlers for eye tracking events
  handleAddingEye(data: { allowed: boolean; fingerprint: string; shareId: string; ip: string; hasVisited: boolean }) {
    console.log('Global add-eye event received:', data);
    this.userService.addVisitor(data);
  }

  handleRemovingEye(data: { shareId: string; fingerprint: string; ip: string }) {
    console.log('Global remove-eye event received:', data);
    this.userService.removeVisitor(data.shareId, data.fingerprint, data.ip);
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


