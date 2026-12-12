import { Component, OnInit, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import {
  ExpirationCleanoutDetails,
  NetworkService,
} from 'src/app/services/network-service/network.service';

@Component({
  selector: 'app-cleanout-details',
  templateUrl: './cleanout-details.component.html',
  styleUrls: ['./cleanout-details.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class CleanoutDetailsComponent implements OnInit {
  constructor(private route: ActivatedRoute, private network: NetworkService) {}

  public cleanoutDetails: ExpirationCleanoutDetails;

  ngOnInit(): void {
    this.route.paramMap.subscribe(params => {
      const handoutid = params.get('handoutid');
      if (handoutid) {
        this.getHandoutDetails(handoutid);
      }
    });
  }

  private getHandoutDetails(handoutid: string) {
    this.network.getHandoutAdminDetails(handoutid).subscribe(res => {
      this.cleanoutDetails = res;
    });
  }
}
