import { Role } from '../domain/role';

export class UserResponse {
  id: number;
  name: string;
  email: string;
  role: Role;
}
