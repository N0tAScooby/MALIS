import { Component, OnInit, ChangeDetectionStrategy } from '@angular/core';
import {
  NetworkService,
  NewUserForMerge,
  OldUserForMerge,
} from 'src/app/services/network-service/network.service';
import { MessageService } from 'src/app/services/message-service/message.service';

// Admin "User Linking" page: merge a new OIDC user onto an old (pre-OIDC)
// profile so the old order/handout history becomes visible to the new identity.
// The old SuperTokens tables stay read-only; linking only sets
// oidc_identity.linked_profileid.
@Component({
  selector: 'app-user-linking',
  templateUrl: './user-linking.component.html',
  styleUrls: ['./user-linking.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class UserLinkingComponent implements OnInit {
  public newUsers: NewUserForMerge[] = [];
  public oldUsers: OldUserForMerge[] = [];
  public selectedNew: NewUserForMerge | null = null;
  public selectedOld: OldUserForMerge | null = null;

  public newColumns = ['select', 'name', 'organisation', 'email'];
  public oldColumns = ['select', 'name', 'organisation', 'email', 'role'];

  constructor(
    private network: NetworkService,
    private message: MessageService
  ) {}

  ngOnInit(): void {
    this.loadData();
  }

  private loadData() {
    this.network.getUsersForMerge().subscribe(
      res => {
        this.newUsers = res.new_users ?? [];
        this.oldUsers = res.old_users ?? [];
        this.selectedNew = null;
        this.selectedOld = null;
      },
      () => {
        this.message.showToast(
          'Benutzer zum Verknüpfen konnten nicht geladen werden.'
        );
      }
    );
  }

  public selectNew(user: NewUserForMerge) {
    this.selectedNew = user;
  }

  public selectOld(user: OldUserForMerge) {
    this.selectedOld = user;
  }

  public canLink(): boolean {
    return this.selectedNew != null && this.selectedOld != null;
  }

  public link() {
    if (!this.canLink()) {
      return;
    }
    this.network
      .linkUser(this.selectedNew!.oidc_subject, this.selectedOld!.profileid)
      .subscribe(
        () => {
          this.message.showToast('Benutzer erfolgreich verknüpft.');
          this.loadData();
        },
        () => {
          this.message.showToast('Verknüpfen fehlgeschlagen.');
        }
      );
  }
}
