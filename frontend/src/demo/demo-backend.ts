// In-memory stand-in for the Go backend, used only by the static demo. It starts
// from data/fixtures.json (recorded from a backend filled with
// backend/scripts/seed-dev.sql) and forgets every change on reload.
import {
  HttpErrorResponse,
  HttpEvent,
  HttpInterceptor,
  HttpRequest,
  HttpResponse,
} from '@angular/common/http';
import { Injectable } from '@angular/core';
import { from, Observable, of, throwError } from 'rxjs';
import { delay } from 'rxjs/operators';

import { demoLanguage, translateSampleData } from './language';

let db: Record<string, any> = {};

export async function loadFixtures(): Promise<void> {
  db = await (await fetch('demo-data/fixtures.json')).json();
  if (demoLanguage() === 'en') {
    db = translateSampleData(db);
  }
}

/** The sample person the visitor sees the app as, one per role. */
export const DEMO_ROLES = [
  { label: 'Administrator', profileid: 1 },
  { label: 'Warehouse team', profileid: 4 },
  { label: 'Member', profileid: 5 },
];

export const currentProfile = (): number => db['/profile'].profileid;

export function switchProfile(profileid: number) {
  db['/profile'] = db['/admin/users'].find(
    (user: any) => user.profileid === profileid
  );
}

/** Answers that depend on the path; everything else is stored as recorded. */
function read(path: string) {
  const ownOrders = /^\/purchase\/(\d+)$/.exec(path);
  if (ownOrders) {
    return orders().filter(o => o.profileid === Number(ownOrders[1]));
  }
  const item = /^\/item\/(\d+)$/.exec(path);
  if (item) {
    return findItem(Number(item[1]));
  }
  return db[path] ?? [];
}

const now = () => new Date().toISOString();
const nextId = (list: any[], key: string) =>
  Math.max(0, ...list.map(entry => entry[key])) + 1;
const items = (): any[] => db['/items'];
const orders = (): any[] => db['/purchases'];
const findItem = (id: number) => items().find(i => i.itemid === id);
const findOrder = (id: number) => orders().find(o => o.orderid === id);
const orderItems = (id: number): any[] => (db[`/purchase/items/${id}`] ??= []);
const summary = (id: number): any[] => (db[`/handouts/summary/${id}`] ??= []);

function orderLine(itemid: number, amount: number) {
  const item = findItem(itemid);
  return {
    ...item,
    amount,
    price: null,
    last_price: item.price ?? null,
    amountinstorage: item.amount,
  };
}

function bookHandout(body: any): { status: number; body: unknown } {
  const shortages = body.items
    .filter((line: any) => line.amount > findItem(line.itemid).amount)
    .map((line: any) => ({
      itemid: line.itemid,
      name: findItem(line.itemid).name,
      requested: line.amount,
      in_storage: findItem(line.itemid).amount,
    }));
  if (shortages.length && !body.force) {
    return {
      status: 409,
      body: { error: 'not_enough_items_in_storage', shortages },
    };
  }

  const handoutid = Date.now();
  const booked = body.items.map((line: any) => {
    const item = findItem(line.itemid);
    item.amount = Math.max(0, item.amount - line.amount);
    return { ...item, amount: line.amount };
  });

  if (body.orderid) {
    for (const line of booked) {
      const ordered = orderItems(body.orderid).find(
        o => o.itemid === line.itemid
      );
      if (ordered) {
        ordered.amountinstorage = findItem(line.itemid).amount;
      }
      summary(body.orderid).push({
        itemid: line.itemid,
        handoutid,
        item: line.name,
        unitsize: line.unitsize,
        handedoutamount: line.amount,
        priceperunit: ordered?.price ?? null,
        orderedamount: ordered?.amount ?? line.amount,
        handoutdate: now(),
      });
    }
  }

  if (body.expirationcleanup) {
    const me = db['/profile'];
    const handout = {
      handoutid,
      admin_user_firstname: me.firstname,
      admin_user_lastname: me.lastname,
      expirationcleanup: true,
      handout_comment: body.comment,
      handoutdate: now(),
    };
    db['/handouts/cleanups'].unshift(handout);
    db[`/handout/${handoutid}`] = { Handout: handout, Items: booked };
  }
  return { status: 200, body: {} };
}

function deleteHandout(handoutid: number) {
  for (const key of Object.keys(db)) {
    if (key.startsWith('/handouts/summary/')) {
      for (const row of db[key]) {
        if (row.handoutid === handoutid) {
          findItem(row.itemid).amount += row.handedoutamount;
        }
      }
      db[key] = db[key].filter((row: any) => row.handoutid !== handoutid);
    }
  }
  db['/handouts/cleanups'] = db['/handouts/cleanups'].filter(
    (h: any) => h.handoutid !== handoutid
  );
}

/** Applies a changing request. Anything not listed just succeeds. */
function write(method: string, path: string, body: any) {
  const route = `${method} ${path.replace(/\d+/g, ':n')}`;
  const ids = (path.match(/\d+/g) ?? []).map(Number);

  switch (route) {
    case 'POST /purchases': {
      const me = db['/profile'];
      const orderid = nextId(orders(), 'orderid');
      orders().unshift({
        ...body,
        items: undefined,
        orderid,
        date: now(),
        isclosed: false,
        profileid: me.profileid,
        firstname: me.firstname,
        lastname: me.lastname,
        organisation: me.organisation,
      });
      db[`/purchase/items/${orderid}`] = body.items.map((line: any) =>
        orderLine(line.id, line.amount)
      );
      db[`/purchase/${orderid}/usage`] = body.usage;
      break;
    }
    case 'PUT /purchase/:n/items/add':
      for (const line of body.items) {
        orderItems(ids[0]).push(orderLine(line.itemid, line.amount));
      }
      break;
    case 'PUT /purchase/:n/usage':
      db[path] = body.usage;
      findOrder(ids[0]).usage = body.usage;
      break;
    case 'PUT /purchase/close/:n':
    case 'PUT /purchase/open/:n':
      findOrder(ids[0]).isclosed = path.includes('close');
      break;
    case 'PUT /purchase/:n/item/:n/:n':
      orderItems(ids[0]).find(i => i.itemid === ids[1]).amount = ids[2];
      break;
    case 'DELETE /purchase/:n/item/:n':
      db[`/purchase/items/${ids[0]}`] = orderItems(ids[0]).filter(
        i => i.itemid !== ids[1]
      );
      break;
    case 'PUT /purchase/item/price': {
      const line = orderItems(body.orderid).find(i => i.itemid === body.itemid);
      line.price = line.last_price = body.price;
      Object.assign(findItem(body.itemid), {
        price: body.price,
        price_updated_at: now(),
      });
      break;
    }
    case 'POST /handouts':
      return bookHandout(body);
    case 'DELETE /handout/:n':
      deleteHandout(ids[0]);
      break;
    case 'POST /items':
      items().push({ ...body, itemid: nextId(items(), 'itemid') });
      break;
    case 'PUT /items':
    case 'PUT /item/amount':
    case 'PUT /item/availability':
    case 'PUT /item/wantedamount':
      Object.assign(findItem(body.itemid), body);
      break;
    case 'PUT /item/softdelete':
      db['/items'] = items().filter(i => i.itemid !== body.itemid);
      break;
    case 'POST /burdenaccounts':
      db['/burdenaccounts'].push({
        ...body,
        burden_account_id: nextId(db['/burdenaccounts'], 'burden_account_id'),
        isdeleted: false,
        created_at: now(),
      });
      break;
    case 'DELETE /burdenaccounts/:n':
      db['/burdenaccounts'] = db['/burdenaccounts'].filter(
        (a: any) => a.burden_account_id !== ids[0]
      );
      break;
    case 'PUT /admin/user/role':
    case 'PUT /admin/user/block/':
      Object.assign(
        db['/admin/users'].find((u: any) => u.profileid === body.profileid),
        body
      );
      break;
    case 'DELETE /admin/user/:n':
      db['/admin/users'] = db['/admin/users'].filter(
        (u: any) => u.profileid !== ids[0]
      );
      break;
    case 'PUT /user/updateinfo/':
      Object.assign(db['/profile'], body);
      break;
    default:
      break;
  }
  return { status: 200, body: {} };
}

const PDFS: [RegExp, string][] = [
  [/^\/purchase\/picklist\//, 'sammelliste'],
  [/^\/purchase\/bill\/\d+$/, 'rechnung'],
  [/^\/items\/inventoryprintout/, 'inventur'],
  [/^\/mail\/attachment\//, 'rechnung'],
];

@Injectable()
export class DemoBackend implements HttpInterceptor {
  intercept(request: HttpRequest<any>): Observable<HttpEvent<any>> {
    const path = request.url.replace(/^.*\/api\/v1/, '');

    const pdf = PDFS.find(([pattern]) => pattern.test(path));
    if (pdf) {
      return from(
        fetch(`demo-data/${pdf[1]}${demoLanguage() === 'en' ? '-en' : ''}.pdf`)
          .then(response => response.blob())
          .then(body => new HttpResponse({ status: 200, body }))
      );
    }

    if (request.method === 'GET') {
      const data = read(path);
      // a copy, so that components cannot change the stored data by accident
      const body =
        request.responseType === 'text'
          ? JSON.stringify(data)
          : structuredClone(data);
      return of(new HttpResponse({ status: 200, body })).pipe(delay(60));
    }

    const result = write(request.method, path, request.body);
    if (result.status >= 400) {
      return throwError(
        () =>
          new HttpErrorResponse({ status: result.status, error: result.body })
      );
    }
    const body =
      request.responseType === 'blob' ? new Blob() : (result.body as object);
    return of(new HttpResponse({ status: 200, body })).pipe(delay(60));
  }
}
