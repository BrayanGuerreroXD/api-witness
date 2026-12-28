import { ConflictException, Injectable } from '@nestjs/common';
import { User } from './domain/user';
import { CreateUserRequest } from './dto/create-user.request';
import { UpdateUserRequest } from './dto/update-user.request';
import { UserRepository } from './user.repository';

@Injectable()
export class UserService {
  constructor(private readonly userRepository: UserRepository) {}

  list(): User[] {
    return this.userRepository.findAll();
  }

  find(id: number): User | undefined {
    return this.userRepository.findById(id);
  }

  register(request: CreateUserRequest): User {
    if (this.userRepository.findByEmail(request.email)) {
      throw new ConflictException('email already registered');
    }
    return this.userRepository.save({
      name: request.name,
      email: request.email,
      role: request.role,
    });
  }

  update(current: User, request: UpdateUserRequest): User {
    const email = request.email ?? current.email;
    const owner = this.userRepository.findByEmail(email);
    if (owner && owner.id !== current.id) {
      throw new ConflictException('email already registered');
    }
    return this.userRepository.save({
      id: current.id,
      name: request.name ?? current.name,
      email,
      role: request.role ?? current.role,
    });
  }

  delete(user: User): void {
    this.userRepository.delete(user.id);
  }
}
