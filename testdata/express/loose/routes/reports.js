const express = require('express');

const router = express.Router();
const periods = ['daily', 'weekly'];

function syncReports(req, res) {
  const code = req.query.full ? 200 : 202;
  res.status(code).json({ periods });
}

function exportReports(req, res, next) {
  const failure = new Error('quota exceeded');
  failure.statusCode = 429;
  next(failure);
}

router.post('/reports/sync', syncReports);
router.get('/reports/export', exportReports);

for (const period of periods) {
  router.get(`/reports/${period}`, (req, res) => {
    res.json({ period });
  });
}

module.exports = router;
