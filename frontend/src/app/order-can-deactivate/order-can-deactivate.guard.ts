import { Injectable } from '@angular/core';

import { NewOrderComponent } from '../core/main/user-specific-pages/new-order/new-order.component';

@Injectable({
  providedIn: 'root'
})
export class OrderCanDeactivateGuard  {
  
  constructor() {}

  async canDeactivate(
    component: NewOrderComponent,
    
    ): Promise< boolean>  {

      if (component.canLeave) {
        return true;
      }

      if (component.checkEmptyShoppingCart() == 0) {
        return true;
      }

      const val = await component.confirmDialog();
      if (val) {
        component.clearStorage();
      }
      return val;
  }

}