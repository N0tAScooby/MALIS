// replaced by environment.prod.ts in production builds (angular.json)

export const environment = {
  // same origin: ng serve proxies /api to :8080 (proxy.conf.json)
  path: '',
  pathExtension: '/api/v1',
  production: false,
};
