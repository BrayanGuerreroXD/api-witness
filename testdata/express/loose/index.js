const web = require('express');
const config = require('./config');
const { handleError: onError } = require('./middleware/errors');
const notes = require('./routes/notes');
const { tagRouter: labels } = require('./routes/tags');
const reports = require('./routes/reports');
const admin = require('./routes/admin');

const API = '/api';

const app = web();

app.use(web.json());
app.use(`${API}/notes`, notes);
app.use(API + '/tags', labels);
app.use(config.basePath, reports);
app.use(process.env.ADMIN_PREFIX || config.adminPrefix, admin);
app.use(onError);

app.listen(config.port);

module.exports = app;
