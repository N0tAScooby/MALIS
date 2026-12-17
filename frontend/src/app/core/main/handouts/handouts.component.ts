import {
  Component,
  OnInit,
  ChangeDetectionStrategy,
} from '@angular/core';
import { MatDialog } from '@angular/material/dialog';
import { MalisTableColumn } from 'src/app/shared/malis-table/malis-table.component';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import {
  Handout,
  NetworkService,
} from 'src/app/services/network-service/network.service';
import { t } from 'src/app/i18n/i18n';

@Component({
  selector: 'app-handouts',
  templateUrl: './handouts.component.html',
  styleUrls: ['./handouts.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class HandoutsComponent implements OnInit {
  public allHandouts: Handout[] = [];

  public tableColumns: MalisTableColumn[] = [
    { key: 'date', label: t('common.date'), type: 'date', get: (h: Handout) => h.handoutdate },
    { key: 'lastname', label: t('common.lastName'), get: (h: Handout) => h.customer_lastname },
    { key: 'firstname', label: t('common.firstName'), get: (h: Handout) => h.customer_firstname },
    { key: 'organisation', label: t('common.organisation'), get: (h: Handout) => h.customer_organisation },
    { key: 'comment', label: t('handouts.comment'), get: (h: Handout) => h.handout_comment },
    {
      key: 'handountadmin',
      label: t('handouts.issuedBy'),
      get: (h: Handout) => `${h.admin_user_firstname} ${h.admin_user_lastname}`,
    },
  ];

  public cardIcon = (_row: Handout) => 'handshake';

  constructor(
    private dialog: MatDialog,
    private network: NetworkService,
    private auth: AuthService
  ) {}

  ngOnInit(): void {
    if (this.auth.getAdminStatus() || this.auth.getClothesMasterStatus()) {
      this.network.getAllHandouts().subscribe(res => {
        this.allHandouts = res;
      });
    } else {
      this.network
        .getUserHandouts(this.auth.getUserInfo().profileid.toString())
        .subscribe(res => {
          this.allHandouts = res;
        });
    }

    /*
     * this.network.getAdminHandouts(0).subscribe((res) => {
     *   console.log('get admin handouts', res);
     * })
     */
  }
}
