module.exports = {
  port: Number(process.env.PORT) || 8080,
  basePath: process.env.BASE_PATH || '/shop',
  adminPrefix: ['', 'internal'].join('/'),
};
