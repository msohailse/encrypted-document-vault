import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterOutlet, Router, RouterModule } from '@angular/router';
import { SocketService } from '../socket-service';
import { CookiesService } from '../core/cookies.service';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet, CommonModule, RouterModule],
  templateUrl: './app.html',
  styleUrl: './app.scss'
})
export class App implements OnInit {
  protected title = 'encrypted-document-vault-frontend';
  
  constructor(
    private router: Router,
    private socketService: SocketService,
    protected cookiesService: CookiesService
  ) {}

  ngOnInit() {
    // Check login status on component initialization
    this.socketService.connectAndListenToSocket();
    console.log(this.isLoggedIn(), 'isLoggedIn')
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


