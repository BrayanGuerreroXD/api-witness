import { Router, type Request, type Response } from 'express';
import { createUserSchema, updateUserSchema } from '../schemas.js';
import { userService } from '../service.js';
import { validate } from '../validate.js';

const router = Router();

function listUsers(req: Request, res: Response): void {
  const page = Number(req.query.page ?? 0);
  const size = Number(req.query.size ?? 20);
  const users = userService.list();
  const items = users.slice(page * size, page * size + size);
  res.json({ items, page, total: users.length });
}

function createUser(req: Request, res: Response): void {
  const user = userService.register(req.body);
  res.status(201).json(user);
}

function getUser(req: Request, res: Response): void {
  const user = userService.find(Number(req.params.id));
  if (!user) {
    res.status(404).json({ message: 'user not found' });
    return;
  }
  res.json(user);
}

function updateUser(req: Request, res: Response): void {
  const input = updateUserSchema.parse(req.body);
  const current = userService.find(Number(req.params.id));
  if (!current) {
    res.status(404).json({ message: 'user not found' });
    return;
  }
  res.json(userService.update(current, input));
}

function deleteUser(req: Request, res: Response): void {
  const user = userService.find(Number(req.params.id));
  if (!user) {
    res.status(404).json({ message: 'user not found' });
    return;
  }
  userService.delete(user);
  res.sendStatus(204);
}

router.get('/', listUsers);
router.post('/', validate(createUserSchema), createUser);
router.get('/:id', getUser);
router.put('/:id', updateUser);
router.delete('/:id', deleteUser);

export default router;
