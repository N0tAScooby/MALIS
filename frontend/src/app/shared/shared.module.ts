import { CommonModule } from '@angular/common';
import { NgModule } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatPaginatorModule } from '@angular/material/paginator';
import { MatSlideToggleModule } from '@angular/material/slide-toggle';
import { MatTableModule } from '@angular/material/table';
import { RoleLabelPipe, TPipe } from '../i18n/i18n';
import { MalisActionBarComponent } from './malis-action-bar';
import { MalisEmptyStateComponent } from './malis-empty-state';
import { MalisQtyStepperComponent } from './malis-qty-stepper';
import { MalisSearchFieldComponent } from './malis-search-field';
import { MalisSectionComponent } from './malis-section';
import { MalisStatusBadgeComponent } from './malis-status-badge';
import { MalisCellDef, MalisTableComponent } from './malis-table/malis-table.component';

const components = [
  MalisSearchFieldComponent,
  MalisStatusBadgeComponent,
  MalisEmptyStateComponent,
  MalisQtyStepperComponent,
  MalisActionBarComponent,
  MalisSectionComponent,
  MalisCellDef,
  MalisTableComponent,
];

@NgModule({
  declarations: components,
  imports: [
    TPipe,
    RoleLabelPipe,
    CommonModule,
    FormsModule,
    MatButtonModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MatPaginatorModule,
    MatSlideToggleModule,
    MatTableModule,
  ],
  exports: [
    CommonModule,
    FormsModule,
    MatButtonModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MatPaginatorModule,
    MatSlideToggleModule,
    MatTableModule,
    TPipe,
    RoleLabelPipe,
    ...components,
  ],
})
export class SharedModule {}
