import express from 'express';

// Test code: the route below is not part of the API.
const app = express();

app.post('/api/test/reset', (req, res) => {
  res.sendStatus(205);
});
