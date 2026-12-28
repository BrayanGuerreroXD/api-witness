import { z } from 'zod';

export const roleSchema = z.enum(['ADMIN', 'MEMBER']);

export const addressSchema = z.object({
  street: z.string().min(1),
  city: z.string().min(1).max(60),
});

export const createUserSchema = z.object({
  name: z.string().min(2).max(100),
  email: z.email(),
  role: roleSchema,
  address: addressSchema.optional(),
});

export const updateUserSchema = z.object({
  name: z.string().min(2).max(100),
  email: z.email(),
  role: roleSchema,
});

export type CreateUser = z.infer<typeof createUserSchema>;
export type UpdateUser = z.infer<typeof updateUserSchema>;
