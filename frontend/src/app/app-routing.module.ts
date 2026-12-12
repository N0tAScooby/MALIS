import { NgModule } from '@angular/core';
import { RouterModule, Routes } from '@angular/router';
import { LoginpageComponent } from './core/auth/loginpage/loginpage.component';
import { HomeComponent } from './core/main/home/home.component';
import { OrdersComponent } from './core/main/orders/orders.component';
import { PersonalComponent } from './core/main/personal/personal.component';
import { AuthGuardService } from './interceptors/auth-guard/auth-guard.service';
import { AdminGuardService } from './interceptors/admin-guard/admin-guard.service';
import { InventoryComponent } from './core/main/inventory/inventory.component';
import { HandoutsComponent } from './core/main/handouts/handouts.component';
import { EditOrderDialogComponent } from './core/dialogs/edit-order-dialog/edit-order-dialog.component';
import { OrderDetailsComponent } from './core/main/order-details/order-details.component';
import { OrderUserDetailsComponent } from './core/main/user-specific-pages/order-user-details/order-user-details.component';
import { UsersComponent } from './core/main/users/users.component';
import { ExpirationCleanoutComponent } from './core/main/expiration-cleanout/expiration-cleanout.component';
import { CleanoutDetailsComponent } from './core/main/cleanout-details/cleanout-details.component';
import { CreateExpirationCleanoutComponent } from './core/main/create-exipration-cleanout/create-expiration-cleanout';
import { EmailQueueOverviewComponent } from './core/main/email-queue-overview/email-queue-overview.component';
import { AddItemToOrderComponent } from './core/dialogs/add-items-to-order-dialog/add-items-to-order-dialog.component';
import { NewOrderComponent } from './core/main/user-specific-pages/new-order/new-order.component';
import { OrderCanDeactivateGuard } from './order-can-deactivate/order-can-deactivate.guard';
import { BurdenAccountsComponent } from './core/main/burden-accounts/burden-accounts.component';
import { NewClothesOrderComponent } from './core/main/user-specific-pages/new-clothes-order/new-clothes-order.component';
import { UserLinkingComponent } from './core/main/user-linking/user-linking.component';

const routes: Routes = [
  { path: 'login', component: LoginpageComponent },
  { path: '', redirectTo: '/home/orders', pathMatch: 'full' },
  {
    path: 'home',
    component: HomeComponent,
    canActivate: [AuthGuardService],
    children: [
      {
        path: 'orders',
        component: OrdersComponent,
      },
      // { path: 'bills', component: BillsComponent},
      { path: 'personal', component: PersonalComponent },
      // { path: 'handouts', component: HandoutsComponent},
      {
        path: 'inventory',
        component: InventoryComponent,
        canActivate: [AdminGuardService],
        data: { roles: ['klamottenmeister', 'admin', 'hausel'] },
      },
      { path: '', redirectTo: '/home/orders', pathMatch: 'full' },
      {
        path: 'orders/details/:order',
        component: OrderDetailsComponent,
        canActivate: [AdminGuardService],
        data: { roles: ['klamottenmeister', 'admin', 'hausel'] },
      },
      {
        path: 'orders/user-details/:order',
        component: OrderUserDetailsComponent,
      },
      {
        path: 'orders/new-order',
        component: NewOrderComponent,
        canDeactivate: [OrderCanDeactivateGuard],
      },
      {
        path: 'orders/new-clothes-order',
        component: NewClothesOrderComponent,
        canDeactivate: [OrderCanDeactivateGuard],
      },
      {
        path: 'user',
        component: UsersComponent,
        canActivate: [AdminGuardService],
        data: { roles: ['admin', 'hausel'] },
      },
      {
        path: 'user-linking',
        component: UserLinkingComponent,
        canActivate: [AdminGuardService],
        data: { roles: ['admin', 'hausel'] },
      },
      {
        path: 'expirationcleanout',
        component: ExpirationCleanoutComponent,
        canActivate: [AdminGuardService],
        data: { roles: ['klamottenmeister', 'admin', 'hausel'] },
      },
      {
        path: 'expirationcleanout/details/:handoutid',
        component: CleanoutDetailsComponent,
        canActivate: [AdminGuardService],
        data: { roles: ['klamottenmeister', 'admin', 'hausel'] },
      },
      {
        path: 'expirationcleanout-newcleanout',
        component: CreateExpirationCleanoutComponent,
        canActivate: [AdminGuardService],
        data: { roles: ['klamottenmeister', 'admin', 'hausel'] },
      },
      {
        path: 'mails',
        component: EmailQueueOverviewComponent,
        canActivate: [AdminGuardService],
        data: { roles: ['klamottenmeister', 'admin', 'hausel'] },
      },
      {
        path: 'burdenaccounts',
        component: BurdenAccountsComponent,
        canActivate: [AdminGuardService],
        data: { roles: ['klamottenmeister', 'admin', 'hausel'] },
      },
    ],
  },
];

@NgModule({
  imports: [RouterModule.forRoot(routes)],
  exports: [RouterModule],
})
export class AppRoutingModule {}
