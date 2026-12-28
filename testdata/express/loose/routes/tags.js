const express = require('express');
const Joi = require('joi');
const { validate: check } = require('../middleware/validate');

const tagSchema = Joi.object({
  label: Joi.string().min(2).max(30).required(),
  colour: Joi.string().valid('red', 'green'),
  contact: Joi.string().email(),
});

const renameSchema = Joi.object({
  label: Joi.string().min(2).required(),
});

const tagRouter = express.Router();

function createTag(req, res) {
  res.status(201).json(req.body);
}

function renameTag(req, res) {
  const { error, value } = renameSchema.validate(req.body);
  if (error) {
    return res.status(422).json({ message: error.message });
  }
  return res.json(value);
}

tagRouter.post('/', check(tagSchema), createTag);
tagRouter.patch('/:id', renameTag);

exports.tagRouter = tagRouter;
