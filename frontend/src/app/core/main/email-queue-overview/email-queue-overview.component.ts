import { Component, ChangeDetectionStrategy } from '@angular/core';
import { MatDialog, MatDialogRef } from '@angular/material/dialog';
import { MessageService } from 'src/app/services/message-service/message.service';
import {
  Mail,
  NetworkService,
} from 'src/app/services/network-service/network.service';
import { MalisTableColumn } from 'src/app/shared/malis-table/malis-table.component';

@Component({
  selector: 'app-email-queue-overview',
  templateUrl: './email-queue-overview.component.html',
  styleUrls: ['./email-queue-overview.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class EmailQueueOverviewComponent {
  public mails: Mail[] = [];

  public tableColumns: MalisTableColumn[] = [
    { key: 'emailid', label: 'Email Id' },
    { key: 'emailtype', label: 'Typ' },
    { key: 'subject', label: 'Subjekt' },
    { key: 'created_at', label: 'Erstellt um', type: 'date' },
    { key: 'sentto', label: 'Gesendet an' },
    { key: 'has_attachment', label: 'Anhang', type: 'template', align: 'center' },
    {
      key: 'issent',
      label: 'Gesendet',
      type: 'icon',
      align: 'center',
      get: (m: Mail) => !!m.issent,
      iconMap: { true: 'check_circle', false: 'block' },
    },
    {
      key: 'wont_send',
      label: 'Versand möglich',
      type: 'icon',
      align: 'center',
      get: (m: Mail) => !!m.wont_send,
      iconMap: { true: 'block', false: 'check_circle' },
    },
  ];

  public cardIcon = (_row: Mail) => 'mail';

  constructor(
    private network: NetworkService,
    private messageService: MessageService
  ) {
    this.receiveNewData();
  }

  public downloadAttachment(id: number) {
    this.network.downloadPDFAttachment(id).subscribe(pdf => {
      this.downloadBillPdf(pdf);
    });

    /*
     *  this.network.createBillingPDF(9, 'n', 'n', 'd').subscribe(pdf => {
     *    this.downloadBillPdf(pdf);
     *  });
     */
  }

  private downloadBillPdf(blob: Blob) {
    const downloadURL = window.URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = downloadURL;
    link.download = 'Rechnung.pdf';
    link.click();
  }

  private receiveNewData() {
    this.network.getAllMails().subscribe(mails => {
      this.mails = mails as [];

      this.mails.forEach(mail => {
        if (mail.emailtype == 'BillingMail') {
          mail.emailtype = 'Rechnung';
        } else if (mail.emailtype == 'OrderReceipt') {
          mail.emailtype = 'Bestellbestätigung';
        }
      });
    });
  }
}
