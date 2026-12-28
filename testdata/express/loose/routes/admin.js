const express = require('express');

const router = express.Router();

router.delete('/cache', (req, res) => {
  res.sendStatus(204);
});

module.exports = router;
