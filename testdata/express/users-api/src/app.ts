import express from 'express';
import { errorHandler } from './errors.js';
import { apiRouter } from './routes/index.js';

export const app = express();

app.use(express.json());
app.use('/api', apiRouter);
app.use(errorHandler);
