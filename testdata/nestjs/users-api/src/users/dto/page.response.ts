export class PageResponse<T> {
  items: T[];
  page: number;
  total: number;
}
