/* eslint-disable max-lines */
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { Order } from 'src/app/core/main/orders/orders.component';
import { environment } from 'src/environments/environment';

@Injectable({
  providedIn: 'root',
})
export class NetworkService {
  private path = environment.path;
  private pathExtension = environment.pathExtension;

  constructor(private http: HttpClient) {}

  // OIDC, handled by the backend with a session cookie

  /**
   * Returned as text: 401 = not logged in, {no_profile: true, ...} = logged in
   * without a profile, otherwise the profile.
   */
  public getProfile() {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get(this.path + this.pathExtension + '/profile', {
      headers: headers,
      withCredentials: true,
      responseType: 'text',
    });
  }

  /** Creates the app profile after the first OIDC login. */
  public register(
    firstname: string,
    lastname: string,
    organisation: string,
    telephone: string
  ) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.post(
      this.path + this.pathExtension + '/profile',
      {
        firstname: firstname,
        lastname: lastname,
        organisation: organisation,
        telephone: telephone,
      },
      { headers: headers, withCredentials: true }
    );
  }

  /** GET /api/v1/logout — clears the backend session cookie. */
  public logout() {
    return this.http.get(this.path + this.pathExtension + '/logout', {
      withCredentials: true,
      responseType: 'text',
    });
  }

  public updateUserData(
    firstname: string,
    lastname: string,
    organisation: string,
    profileid: number,
    telephone: string,
    email: string
  ) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path + this.pathExtension + '/user/updateinfo/',
      { firstname, lastname, organisation, profileid, telephone, email },
      { headers: headers, withCredentials: true }
    );
  }

  /** Anonymisiert das eigene Konto. 409 "last_admin" beim letzten Admin. */
  public deleteOwnAccount() {
    return this.http.delete(this.path + this.pathExtension + '/user/me', {
      withCredentials: true,
      responseType: 'text',
    });
  }

  /** Anonymisiert einen Benutzer; 403 bei sich selbst. */
  public adminAnonymizeUser(profileid: number) {
    return this.http.delete(
      this.path + this.pathExtension + '/admin/user/' + profileid,
      { withCredentials: true, responseType: 'text' }
    );
  }

  public changeUserBlockedStatus(profileid: number, selectedBlocked: boolean) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path + this.pathExtension + '/admin/user/block/',
      { isblocked: selectedBlocked, profileid: profileid },
      { headers: headers, withCredentials: true }
    );
  }

  //###################### endregion AUTH ######################

  //###################### region ITEM ######################

  /** get all items */
  public getAllItems() {
    return this.http.get<Item[]>(this.path + this.pathExtension + '/items', {
      withCredentials: true,
    });
  }

  public createitem(
    manufacturerId: string,
    deliverer: string,
    name: string,
    amount: number,
    unitsize: string,
    wantedamount: number,
    keywords: string,
    category: number
  ) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.post(
      this.path + this.pathExtension + '/items',
      {
        deliverer: deliverer,
        manufacturer_id: manufacturerId.trim(),
        amount: amount,
        isavailablefororder: true,
        name: name.trim(),
        unitsize: unitsize.trim(),
        wantedamount: wantedamount,
        keywords: keywords,
        category: category,
      },
      { headers: headers, observe: 'response', withCredentials: true }
    );
  }

  public updateItemAmount(itemid: number, amount: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path + this.pathExtension + '/item/amount',
      { amount: amount, itemid: itemid },
      { headers: headers, observe: 'response', withCredentials: true }
    );
  }

  public updateItem(item: Item) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path + this.pathExtension + '/items',
      {
        amount: item.amount,
        wantedamount: item.wantedamount,
        isavailablefororder: item.isavailablefororder,
        manufacturer_id: item.manufacturer_id.trim(),
        deliverer: item.deliverer.trim(),
        itemid: item.itemid,
        name: item.name.trim(),
        unitsize: item.unitsize.trim(),
        keywords: item.keywords.trim(),
      },
      { headers: headers, observe: 'response', withCredentials: true }
    );
  }

  public updateItemAvailability(itemid: number, isavailablefororder: boolean) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path + this.pathExtension + '/item/availability',
      { isavailablefororder: isavailablefororder, itemid: itemid },
      { headers: headers, observe: 'response', withCredentials: true }
    );
  }

  public deleteItem(itemid: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path + this.pathExtension + '/item/softdelete',
      { itemid: itemid },
      { headers: headers, observe: 'response', withCredentials: true }
    );
  }

  public updateWantedAmount(itemid: number, wantedamount: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path + this.pathExtension + '/item/wantedamount',
      { itemid: itemid, wantedamount: wantedamount },
      { headers: headers, observe: 'response', withCredentials: true }
    );
  }

  //###################### endregion ITEM ######################

  //###################### region ORDER ######################

  public createOrder(
    comment: string,
    usage: string,
    items: { amount: number; id: number; category: number }[],
    burdenAccountID: number | null,
    category: number
  ) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.post(
      this.path + this.pathExtension + '/purchases',
      {
        items: items,
        comment: comment,
        usage: usage,
        burden_account_id: burdenAccountID,
        category: category,
      },
      { headers: headers, withCredentials: true }
    );
  }

  public addItemsToOrder(
    orderid: number,
    items: { itemid: number; amount: number; orderid: number }[]
  ) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path + this.pathExtension + '/purchase/' + orderid + '/items/add',
      { items: items },
      { headers: headers, withCredentials: true }
    );
  }

  public getOrderUsage(orderid: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<string>(
      this.path + this.pathExtension + '/purchase/' + orderid + '/usage',
      { headers: headers, withCredentials: true }
    );
  }

  public updateOrderUsage(orderid: number, usage: string) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path + this.pathExtension + '/purchase/' + orderid + '/usage',
      { usage: usage },
      { headers: headers, withCredentials: true }
    );
  }

  public getAllUserPurchases(args: { admin: boolean; userid?: string }) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    if (!args.admin) {
      return this.http.get<Order[]>(
        this.path + this.pathExtension + '/purchase/' + args.userid,
        { headers: headers, withCredentials: true }
      );
    } else {
      return this.http.get<Order[]>(
        this.path + this.pathExtension + '/purchases',
        { headers: headers, withCredentials: true }
      );
    }
  }

  public getAllPurchasedItem(id: string) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<ItemDetails[]>(
      this.path + this.pathExtension + '/purchase/items/' + id,
      { headers: headers, withCredentials: true }
    );
  }

  public openOrderStatus(id: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path + this.pathExtension + '/purchase/open/' + id,
      { headers: headers, withCredentials: true }
    );
  }

  public closeOrderStatus(id: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path + this.pathExtension + '/purchase/close/' + id,
      { headers: headers, withCredentials: true }
    );
  }

  //###################### endregion ORDER ######################

  //###################### region HANDOUT ######################

  public createHandout(params: HandoutParams, force: boolean = false) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.post(
      this.path + this.pathExtension + '/handouts',
      {
        comment: params.comment,
        customerid: params.customerid,
        expirationcleanup: params.expirationcleanup,
        orderid: params.orderid,
        items: params.items,
        force: force,
      },
      { headers: headers, withCredentials: true }
    );
  }

  public deleteHandout(id: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.delete(this.path + this.pathExtension + '/handout/' + id, {
      headers: headers,
      withCredentials: true,
    });
  }

  public getAllHandouts() {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<Handout[]>(
      this.path + this.pathExtension + '/handouts/all',
      { headers: headers, withCredentials: true }
    );
  }

  public getAllExpirationCleanups() {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<ExpirationCleanout[]>(
      this.path + this.pathExtension + '/handouts/cleanups',
      { headers: headers, withCredentials: true }
    );
  }

  public getUserHandouts(userid: string) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<Handout[]>(
      this.path + this.pathExtension + '/handouts/' + userid,
      { headers: headers, withCredentials: true }
    );
  }

  public getAdminHandouts(adminid: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<any>(
      this.path + this.pathExtension + '/handouts/admin/' + adminid.toString(),
      { headers: headers, withCredentials: true }
    );
  }

  public getHandoutSummary(id: string) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<HandedoutItems[]>(
      this.path + this.pathExtension + '/handouts/summary/' + id,
      { headers: headers, withCredentials: true }
    );
  }

  public getItem(id: string) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<any>(this.path + this.pathExtension + '/item/' + id, {
      headers: headers,
      withCredentials: true,
    });
  }

  public updatePrice(itemid: number, orderid: number, price: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path + this.pathExtension + '/purchase/item/price',
      { itemid: itemid, orderid: orderid, price: price },
      { headers: headers, observe: 'response', withCredentials: true }
    );
  }

  public createBillingPDF(
    orderid: number,
    firstname: string,
    lastname: string,
    organisation: string
  ) {
    // POST for the same reason as mailBillingPDF: no names in URLs
    return this.http.post(
      this.path + this.pathExtension + '/purchase/bill/' + orderid,
      { firstname, lastname, organisation },
      { withCredentials: true, responseType: 'blob' }
    );
  }

  public getPickListPDF(orderid: number) {
    return this.http.get(
      this.path + this.pathExtension + '/purchase/picklist/' + orderid,
      { withCredentials: true, responseType: 'blob' }
    );
  }

  public mailBillingPDF(
    orderid: number,
    firstname: string,
    lastname: string,
    organisation: string,
    email: string
  ) {
    // POST with a JSON body: names and the address must not end up in URLs
    // (request logs, proxies). responseType 'blob' keeps the error handling
    // in order-details (err.error.text()) unchanged.
    return this.http.post(
      this.path + this.pathExtension + '/purchase/bill/mail/' + orderid,
      { firstname, lastname, organisation, mailaddress: email },
      { withCredentials: true, responseType: 'blob' }
    );
  }

  public getHandoutAdminDetails(handoutid: string) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<ExpirationCleanoutDetails>(
      this.path + this.pathExtension + '/handout/' + handoutid,
      { headers: headers, withCredentials: true }
    );
  }

  //###################### endregion HANDOUT ######################

  //###################### region ADMIN ######################

  public getInventoryPrintout() {
    return this.http.get(
      this.path + this.pathExtension + '/items/inventoryprintout/',
      { withCredentials: true, responseType: 'blob' }
    );
  }

  public getUsers() {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<User[]>(
      this.path + this.pathExtension + '/admin/users',
      { headers: headers, withCredentials: true }
    );
  }

  //###################### region USER LINKING ######################
  // Admin User Linking — merge a new OIDC user onto an old (pre-OIDC) profile so
  // the old order/handout history becomes visible. Reversible via unlink.

  public getUsersForMerge() {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<UsersForMerge>(
      this.path + this.pathExtension + '/admin/users-for-merge',
      { headers: headers, withCredentials: true }
    );
  }

  public linkUser(oidcSubject: string, oldProfileId: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.post(
      this.path + this.pathExtension + '/admin/link-user',
      { oidc_subject: oidcSubject, old_profile_id: oldProfileId },
      { headers: headers, observe: 'response', withCredentials: true }
    );
  }

  public unlinkUser(oidcSubject: string) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.post(
      this.path + this.pathExtension + '/admin/unlink-user',
      { oidc_subject: oidcSubject },
      { headers: headers, observe: 'response', withCredentials: true }
    );
  }

  //###################### endregion USER LINKING ######################

  public changeUserRole(userid: number, role: string) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path + this.pathExtension + '/admin/user/role',
      { profileid: userid, role: role },
      { headers: headers, observe: 'response', withCredentials: true }
    );
  }

  public getRoles() {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get(this.path + this.pathExtension + '/users/roles/all', {
      headers: headers,
      withCredentials: true,
    });
  }

  public getAdminRoles() {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<any>(
      this.path + this.pathExtension + '/users/roles/admin',
      { headers: headers, withCredentials: true }
    );
  }

  public getClothesMasterRoles() {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<any>(
      this.path + this.pathExtension + '/users/roles/clothes',
      { headers: headers, withCredentials: true }
    );
  }

  public updateOrderedAmount(amount: number, orderid: number, itemid: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.put(
      this.path +
        this.pathExtension +
        '/purchase/' +
        orderid +
        '/item/' +
        itemid +
        '/' +
        amount,
      {},
      { headers: headers, withCredentials: true }
    );
  }

  public deleteItemFromOrder(orderid: number, itemid: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.delete(
      this.path +
        this.pathExtension +
        '/purchase/' +
        orderid +
        '/item/' +
        itemid,
      { headers: headers, withCredentials: true }
    );
  }

  public getAllMails() {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get(this.path + this.pathExtension + '/mail/' + 'all', {
      headers: headers,
      withCredentials: true,
    });
  }

  public downloadPDFAttachment(emailid: number) {
    return this.http.get(
      this.path + this.pathExtension + '/mail/' + 'attachment/' + emailid,
      {
        withCredentials: true,
        responseType: 'blob',
      }
    );
  }

  // ##################### BurdenAccounts ###########################

  public createBurdenAccount(name: string, kst: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );

    return this.http.post(
      this.path + this.pathExtension + '/burdenaccounts',
      { name: name, kst: kst },
      {
        headers: headers,
        withCredentials: true,
      }
    );
  }

  public getBurdenAccounts() {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );
    return this.http.get<BurdenAccount[]>(
      this.path + this.pathExtension + '/burdenaccounts',
      {
        headers: headers,
        withCredentials: true,
      }
    );
  }
  public deleteBurdenAccount(burden_account_id: number) {
    const headers = new HttpHeaders().append(
      'Content-Type',
      'application/json'
    );

    return this.http.delete(
      this.path + this.pathExtension + '/burdenaccounts/' + burden_account_id,
      {
        headers: headers,
        withCredentials: true,
      }
    );
  }

  //###################### endregion ADMIN ######################
}

export type User = {
  email: string;
  firstname: string;
  isblocked: boolean;
  lastname: string;
  organisation: string;
  role: string;
  telephone: string;
  profileid: number;
  // is_oidc — the profile has its own oidc_identity (a new, post-OIDC user).
  is_oidc?: boolean;
  // linked_to_old — this OIDC account has been linked to an old (pre-OIDC)
  // profile so the old history is visible. Only meaningful when is_oidc is true.
  linked_to_old?: boolean;
};

// guregu/null.String marshals to JSON as the raw string when valid, or null
// when invalid — NOT the {String, Valid} struct shape. So nullable text/varchar
// fields arrive as `string | null`.
export type NullString = string | null;

// NewUserForMerge — an OIDC identity with no linked old profile yet.
export type NewUserForMerge = {
  oidc_subject: string;
  profileid: number;
  email: NullString;
  firstname: string;
  lastname: string;
  organisation: string;
};

// OldUserForMerge — a pre-OIDC profile (supertokens_userid) not yet linked to
// a new OIDC identity.
export type OldUserForMerge = {
  profileid: number;
  organisation: string;
  firstname: string;
  lastname: string;
  telephone: NullString;
  role: string;
  email: NullString;
};

export type UsersForMerge = {
  new_users: NewUserForMerge[];
  old_users: OldUserForMerge[];
};

export type Item = {
  itemid: number;
  manufacturer_id: string;
  deliverer: string;
  amount: number;
  isavailablefororder: boolean;
  name: string;
  keywords: string;
  unitsize: string;
  wantedamount: number;
  category: number;
  // Canonical last-known price + the date it was last verified with the
  // seller. Read-only in the item view; advanced only via the order flow.
  price?: number | null;
  price_updated_at?: string | null;
  keyowrdsArray?: string[];
};

export type BurdenAccount = {
  burden_account_id: number;
  kst: number;
  name: string;
  isdeleted: boolean;
  created_at: string;
};

export type Mail = {
  emailid: number;
  created_at: string;
  emailtype: string;
  subject: string;
  adminfirstname: string;
  adminlastname: string;
  sentto: string;
  issent: string;
  retry_count: number;
  wont_send: boolean;
  html: string;
  pdf_attachment: string;
  has_attachment: boolean;
};

export type ItemBooked = {
  itemid: number;
  manufacturer_id: string;
  deliverer: string;
  amount: number;
  isavailablefororder: boolean;
  name: string;
  unitsize: string;
  wantedamount: number;
  keywords: string;
  isBooked: boolean;
  category: number;
};

export type ItemDetails = {
  itemid: number;
  manufacturer_id: string;
  deliverer: string;
  name: string;
  amount: number;
  price?: number | null;
  // The item's canonical last-known price + the date it was last verified,
  // used to pre-fill the "Preise setzen" input so the admin can bulk-confirm.
  last_price?: number | null;
  price_updated_at?: string | null;
  itemComplete: boolean;
  handedAmount?: number;
  // Summe aller bisherigen Ausgaben dieses Artikels (nur Frontend, aus der Ausgabe-Übersicht berechnet).
  handedoutamount?: number;
  unitsize: string;
  amountinstorage: number;
};

export type ItemBackend = {
  amount: number;
  itemid: number;
  price?: number;
};

// Params for POST /handouts (createHandout / HandoutService.bookHandout).
export type HandoutParams = {
  comment: string;
  customerid: number;
  expirationcleanup: boolean;
  items: ItemBackend[];
  orderid: number | null;
};

// An item the handout asked for more of than is in storage. Returned by the
// backend with the not_enough_items_in_storage error so the frontend can list
// exactly which items are "not in stock" before booking anyway.
export type Shortage = {
  itemid: number;
  name: string;
  requested: number;
  in_storage: number;
};

// Shape of the not_enough_items_in_storage error body (Angular parses the JSON
// error body into err.error).
export type NotEnoughItemsError = {
  error: string;
  shortages: Shortage[];
};

export type Handout = {
  admin_user_firstname: string;
  admin_user_lastname: string;
  customer_firstname: string;
  customer_lastname: string;
  customer_organisation: string;
  expirationcleanup: boolean;
  handout_comment: string;
  handoutdate: string;
  handoutid: number;
  order_comment: string;
  orderdate: string;
  totalprice: number;
};

export type HandedoutItems = {
  itemid: number;
  manufacturerId: string;
  deliverer: string;
  handedoutamount: number;
  handoutdate: string;
  item: string;
  orderedamount: number;
  priceperunit: number;
  handeditemid: number;
  unitsize: string;
  handedAmount?: number;
  handoutid: number;
  amountInStorage: number;
};

export type ExpirationCleanout = {
  admin_user_firstname: string;
  admin_user_lastname: string;
  expirationcleanup: true;
  handout_comment: {
    string: string;
    valid: true;
  };
  handoutdate: string;
  handoutid: number;
};

export type ExpirationCleanoutDetails = {
  Handout: ExpirationCleanout;
  Items: ItemDetails[];
};
