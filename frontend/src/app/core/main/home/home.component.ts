import {
  Component,
  HostListener,
  OnInit,
  ViewChild,
  ChangeDetectionStrategy,
} from '@angular/core';
import { MatSidenav } from '@angular/material/sidenav';
import { Router } from '@angular/router';
import { AuthService } from 'src/app/services/auth-service/auth.service';

interface MalisNavItem {
  label: string;
  icon: string;
  route: string;
  roles?: ('admin' | 'clothesMaster')[];
}
import { BrandingService } from 'src/app/services/branding-service/branding.service';

@Component({
  selector: 'app-home',
  templateUrl: './home.component.html',
  styleUrls: ['./home.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class HomeComponent {
  @ViewChild('sidenav') sidenav: MatSidenav;
  isExpanded = true;
  showSubmenu = false;
  // isShowing = false;
  showSubSubMenu = false;
  public isAdmin = false;
  public isClothesMaster = false;
  public isMobile = false;

  constructor(
    private router: Router,
    private auth: AuthService,
    public branding: BrandingService,
  ) {
    // Profil ist bereits durch den AuthGuard geladen (nur im Speicher).
    this.isAdmin = this.auth.getAdminStatus();
    this.isClothesMaster = this.auth.getClothesMasterStatus();
    this.checkMobile();
  }

  /** Sidenav aus Konfiguration — ersetzt 8 kopierte mat-list-item-Blöcke
   *  mit jeweils eigenem Rollen-@if. */
  public navItems: MalisNavItem[] = [
    { label: 'Bestellungen', icon: 'assignment', route: 'orders' },
    { label: 'Bestand', icon: 'inventory_2', route: 'inventory', roles: ['admin', 'clothesMaster'] },
    { label: 'Ausbuchung', icon: 'inventory', route: 'expirationcleanout', roles: ['admin', 'clothesMaster'] },
    { label: 'Kostenstellen', icon: 'attach_money', route: 'burdenaccounts', roles: ['admin', 'clothesMaster'] },
    { label: 'Emailliste', icon: 'mails', route: 'mails', roles: ['admin', 'clothesMaster'] },
    { label: 'Benutzer', icon: 'group', route: 'user', roles: ['admin'] },
    { label: 'Benutzer verknüpfen', icon: 'link', route: 'user-linking', roles: ['admin'] },
    { label: 'Meine Informationen', icon: 'person', route: 'personal' },
  ];

  public visibleNavItems(): MalisNavItem[] {
    return this.navItems.filter(
      (item) =>
        !item.roles ||
        (item.roles.includes('admin') && this.isAdmin) ||
        (item.roles.includes('clothesMaster') && this.isClothesMaster),
    );
  }

  public isActive(route: string): boolean {
    return this.router.url.startsWith('/home/' + route);
  }

  public navigate(route: string) {
    this.router.navigate(['/home/' + route]);
    if (this.isMobile) {
      this.isExpanded = false;
    }
  }

  public logout() {
    this.auth.logout();
  }

  /** Menü-Knopf: auf dem Handy Seitenleiste ein-/ausblenden, auf dem
   *  Desktop zwischen voller Leiste und schmaler Icon-Leiste wechseln.
   *  Die Desktop-Wahl bleibt über Seitenaufrufe hinweg gespeichert. */
  public toggleNav() {
    this.isExpanded = !this.isExpanded;
    if (!this.isMobile) {
      localStorage.setItem('malis_nav_collapsed', String(!this.isExpanded));
    }
  }

  private checkMobile() {
    const mobile = window.innerWidth < 480;
    // Nur beim Wechsel zwischen Handy und Desktop neu setzen, sonst würde
    // jedes Resize die Wahl des Benutzers überschreiben.
    if (this.mobileInitialized && mobile === this.isMobile) {
      return;
    }
    this.mobileInitialized = true;
    this.isMobile = mobile;
    this.isExpanded = mobile
      ? false
      : localStorage.getItem('malis_nav_collapsed') !== 'true';
  }
  private mobileInitialized = false;

  @HostListener('window:resize', ['$event'])
  onResize(event: any) {
    this.checkMobile();
    // this.innerWidth = window.innerWidth;
  }

  public navigateOrders() {
    this.router.navigate(['home/orders']);
  }
}
