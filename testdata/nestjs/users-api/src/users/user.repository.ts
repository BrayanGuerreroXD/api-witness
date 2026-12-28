import { Injectable } from '@nestjs/common';
import { User } from './domain/user';

@Injectable()
export class UserRepository {
  private readonly users = new Map<number, User>();
  private sequence = 0;

  findAll(): User[] {
    return [...this.users.values()];
  }

  findById(id: number): User | undefined {
    return this.users.get(id);
  }

  findByEmail(email: string): User | undefined {
    return [...this.users.values()].find((user) => user.email === email);
  }

  save(user: Omit<User, 'id'> & { id?: number }): User {
    const stored = { ...user, id: user.id ?? ++this.sequence };
    this.users.set(stored.id, stored);
    return stored;
  }

  delete(id: number): void {
    this.users.delete(id);
  }
}
