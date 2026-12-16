import { Injectable } from '@angular/core';
import { MatPaginatorIntl } from '@angular/material/paginator';

import { t } from './i18n';

@Injectable()
export class MalisPaginatorIntl extends MatPaginatorIntl {
  override itemsPerPageLabel = t('paginator.itemsPerPage');
  override firstPageLabel = t('paginator.firstPage');
  override previousPageLabel = t('paginator.previousPage');
  override nextPageLabel = t('paginator.nextPage');
  override lastPageLabel = t('paginator.lastPage');

  // eslint-disable-next-line class-methods-use-this -- Material calls a field
  override getRangeLabel = (page: number, pageSize: number, length: number) => {
    const total = Math.max(length, 0);
    if (total === 0 || pageSize === 0) {
      return t('paginator.emptyRange', { total });
    }
    const start = page * pageSize;
    /*
     * past the end (rows were removed): show a full page from there, as
     * Material does
     */
    const end =
      start < total ? Math.min(start + pageSize, total) : start + pageSize;
    return t('paginator.range', { start: start + 1, end, total });
  };
}
