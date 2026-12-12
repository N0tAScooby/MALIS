import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { FormsModule, ReactiveFormsModule } from '@angular/forms';
import { MatCardModule } from '@angular/material/card';
import {
  MatDialogModule,
  MatDialogRef,
  MAT_DIALOG_DATA,
} from '@angular/material/dialog';
import { MatListModule } from '@angular/material/list';
import { MatSelectModule } from '@angular/material/select';
import { MatSidenavModule } from '@angular/material/sidenav';
import { MatSnackBarModule } from '@angular/material/snack-bar';
import { MatToolbarModule } from '@angular/material/toolbar';
import { ActivatedRoute, provideRouter, RouterModule } from '@angular/router';
import { of } from 'rxjs';
import { SharedModule } from '../shared/shared.module';

// Gemeinsames Setup für Specs nicht-standalone Komponenten (wie AppModule)
export const MALIS_TEST_IMPORTS: any[] = [
  SharedModule,
  RouterModule,
  ReactiveFormsModule,
  FormsModule,
  MatCardModule,
  MatDialogModule,
  MatListModule,
  MatSelectModule,
  MatSidenavModule,
  MatSnackBarModule,
  MatToolbarModule,
];

export const MALIS_TEST_PROVIDERS: any[] = [
  provideRouter([]),
  provideHttpClient(),
  provideHttpClientTesting(),
  { provide: MatDialogRef, useValue: { close: () => undefined } },
  { provide: MAT_DIALOG_DATA, useValue: {} },
  {
    provide: ActivatedRoute,
    useValue: { snapshot: { params: {} }, params: of({}), queryParams: of({}) },
  },
];
