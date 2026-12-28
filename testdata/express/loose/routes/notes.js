const { Router: makeRouter } = require('express');
const crypto = require('crypto');

const router = makeRouter();
const items = new Map();

function listNotes(req, res) {
  res.json([...items.values()]);
}

function createNote(req, res) {
  const { title, content } = req.body;
  const id = crypto.randomUUID();
  items.set(id, { id, title, content });
  res.status(201).json(items.get(id));
}

function replaceNote(req, res) {
  const pinned = req.body.pinned;
  items.set(req.params.id, { id: req.params.id, pinned });
  res.sendStatus(204);
}

function removeNote(req, res) {
  items.delete(req.params.id);
  res.sendStatus(204);
}

router.route('/').get(listNotes).post(createNote);
router
  .put('/:id', replaceNote)
  .delete('/:id', removeNote);

module.exports = router;
