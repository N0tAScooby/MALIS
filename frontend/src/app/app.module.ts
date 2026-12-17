import {
  inject,
  LOCALE_ID,
  NgModule,
  provideAppInitializer,
} from '@angular/core';
import { BrowserModule } from '@angular/platform-browser';

import { AppRoutingModule } from './app-routing.module';
import { AppComponent } from './app.component';
import { SharedModule } from './shared/shared.module';
import { LoginComponent } from './core/auth/login/login.component';
import { BrowserAnimationsModule } from '@angular/platform-browser/animations';
import { MatCardModule } from '@angular/material/card';
import { MatInputModule } from '@angular/material/input';
import { MatButtonModule } from '@angular/material/button';
import { FormsModule, ReactiveFormsModule } from '@angular/forms';
import {
  HTTP_INTERCEPTORS,
  provideHttpClient,
  withInterceptorsFromDi,
  withXhr,
} from '@angular/common/http';
import { MatToolbarModule } from '@angular/material/toolbar';
import { MatSidenavModule } from '@angular/material/sidenav';
import { MatListModule } from '@angular/material/list';
import { MatIconModule } from '@angular/material/icon';
import { LoginpageComponent } from './core/auth/loginpage/loginpage.component';
import { RegisterComponent } from './core/auth/register/register.component';
import { HomeComponent } from './core/main/home/home.component';
import { OrdersComponent } from './core/main/orders/orders.component';
import { PersonalComponent } from './core/main/personal/personal.component';
import { InventoryComponent } from './core/main/inventory/inventory.component';
import { MatPaginatorModule } from '@angular/material/paginator';
import { MatTableModule } from '@angular/material/table';
import { MatSlideToggleModule } from '@angular/material/slide-toggle';
import { CreateItemDialogComponent } from './core/dialogs/create-item-dialog/create-item-dialog.component';
import { createBurdenAccountDialogComponent } from './core/dialogs/create-burden-account-dialog/create-burden-account-dialog';
import { MatDialogModule } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { CreateOrderDialogComponent } from './core/dialogs/create-order-dialog/create-order-dialog.component';
import { MatPaginatorIntl } from '@angular/material/paginator';
import { currentLocale } from './i18n/i18n';
import { MalisPaginatorIntl } from './i18n/paginator-intl';
import { EditOrderDialogComponent } from './core/dialogs/edit-order-dialog/edit-order-dialog.component';
import { HandoutsComponent } from './core/main/handouts/handouts.component';
import { OrderDetailsComponent } from './core/main/order-details/order-details.component';
import { OrderUserDetailsComponent } from './core/main/user-specific-pages/order-user-details/order-user-details.component';
import { MatSnackBarModule } from '@angular/material/snack-bar';
import { UsersComponent } from './core/main/users/users.component';
import { EditUserComponent } from './core/dialogs/edit-user/edit-user.component';
import { MatSelectModule } from '@angular/material/select';
import { CustomDialogComponent } from './core/dialogs/custom-dialog/custom-dialog.component';
import { ExpirationCleanoutComponent } from './core/main/expiration-cleanout/expiration-cleanout.component';
import { CleanoutDetailsComponent } from './core/main/cleanout-details/cleanout-details.component';
import { MatTableResponsiveDirective } from './directives/mat-table-responsive.directive';
import { CreateExpirationCleanoutComponent } from './core/main/create-exipration-cleanout/create-expiration-cleanout';
import { ExpirationDialogComponent } from './core/dialogs/expiration-dialog/expiration-dialog.component';
import { AddItemToOrderComponent } from './core/dialogs/add-items-to-order-dialog/add-items-to-order-dialog.component';
import { EmailQueueOverviewComponent } from './core/main/email-queue-overview/email-queue-overview.component';
import { NewOrderComponent } from './core/main/user-specific-pages/new-order/new-order.component';
import { BurdenAccountsComponent } from './core/main/burden-accounts/burden-accounts.component';
import { NewClothesOrderComponent } from './core/main/user-specific-pages/new-clothes-order/new-clothes-order.component';
import { UserLinkingComponent } from './core/main/user-linking/user-linking.component';
import { BrandingService } from './services/branding-service/branding.service';

@NgModule({
  declarations: [
    AppComponent,
    LoginComponent,
    LoginpageComponent,
    RegisterComponent,
    // HomeComponent,
    OrdersComponent,
    PersonalComponent,
    InventoryComponent,
    CreateItemDialogComponent,
    createBurdenAccountDialogComponent,
    BurdenAccountsComponent,
    CreateOrderDialogComponent,
    AddItemToOrderComponent,
    EditOrderDialogComponent,
    HandoutsComponent,
    OrderDetailsComponent,
    OrderUserDetailsComponent,
    HomeComponent,
    UsersComponent,
    EditUserComponent,
    CustomDialogComponent,
    ExpirationCleanoutComponent,
    CleanoutDetailsComponent,
    MatTableResponsiveDirective,
    CreateExpirationCleanoutComponent,
    ExpirationDialogComponent,
    EmailQueueOverviewComponent,
    NewOrderComponent,
    NewClothesOrderComponent,
    UserLinkingComponent,
  ],
  bootstrap: [AppComponent],
  imports: [
    BrowserModule,
    AppRoutingModule,
    BrowserAnimationsModule,
    SharedModule,
    MatCardModule,
    MatInputModule,
    MatButtonModule,
    ReactiveFormsModule,
    FormsModule,
    MatToolbarModule,
    MatSidenavModule,
    MatListModule,
    MatIconModule,
    MatPaginatorModule,
    MatTableModule,
    MatSlideToggleModule,
    MatDialogModule,
    MatFormFieldModule,
    MatSnackBarModule,
    MatSelectModule,
  ],
  providers: [
    // read after the app initializer below has loaded the language
    { provide: LOCALE_ID, useFactory: currentLocale },
    { provide: MatPaginatorIntl, useClass: MalisPaginatorIntl },
    provideHttpClient(withXhr(), withInterceptorsFromDi()),
    provideAppInitializer(() => inject(BrandingService).load()),
  ],
})
export class AppModule {}
