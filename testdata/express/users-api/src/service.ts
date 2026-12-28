import { DuplicateEmailError } from './errors.js';
import { UserRepository, userRepository, type User } from './repository.js';
import type { CreateUser, UpdateUser } from './schemas.js';

export class UserService {
  constructor(private readonly repository: UserRepository) {}

  list(): User[] {
    return this.repository.findAll();
  }

  find(id: number): User | undefined {
    return this.repository.findById(id);
  }

  register(input: CreateUser): User {
    if (this.repository.findByEmail(input.email)) {
      throw new DuplicateEmailError();
    }
    return this.repository.save({ name: input.name, email: input.email, role: input.role });
  }

  update(current: User, input: UpdateUser): User {
    const owner = this.repository.findByEmail(input.email);
    if (owner && owner.id !== current.id) {
      throw new DuplicateEmailError();
    }
    return this.repository.save({ id: current.id, ...input });
  }

  delete(user: User): void {
    this.repository.delete(user.id);
  }
}

export const userService = new UserService(userRepository);
