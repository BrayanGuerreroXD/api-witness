import type { NextFunction, Request, Response } from 'express';
import { ZodError } from 'zod';

export class DuplicateEmailError extends Error {}

export function errorHandler(err: unknown, req: Request, res: Response, next: NextFunction): void {
  if (err instanceof ZodError) {
    res.status(400).json({ issues: err.issues });
    return;
  }
  if (err instanceof DuplicateEmailError) {
    res.status(409).json({ message: 'email already registered' });
    return;
  }
  next(err);
}
