package com.example.users.service;

import java.util.List;
import java.util.Optional;

import com.example.users.domain.DuplicateEmailException;
import com.example.users.domain.User;
import com.example.users.repository.UserRepository;
import com.example.users.web.dto.CreateUserRequest;
import com.example.users.web.dto.UpdateUserRequest;
import org.springframework.stereotype.Service;

@Service
public class UserService {

    private final UserRepository userRepository;

    public UserService(UserRepository userRepository) {
        this.userRepository = userRepository;
    }

    public List<User> list() {
        return userRepository.findAll();
    }

    public Optional<User> find(Long id) {
        return userRepository.findById(id);
    }

    public User register(CreateUserRequest request) {
        if (userRepository.existsByEmail(request.email())) {
            throw new DuplicateEmailException(request.email());
        }
        return userRepository.save(new User(null, request.name(), request.email(), request.role()));
    }

    public User update(User current, UpdateUserRequest request) {
        Optional<User> owner = userRepository.findByEmail(request.getEmail());
        if (owner.isPresent() && !owner.get().id().equals(current.id())) {
            throw new DuplicateEmailException(request.getEmail());
        }
        return userRepository.save(
                new User(current.id(), request.getName(), request.getEmail(), request.getRole()));
    }

    public void delete(User user) {
        userRepository.delete(user.id());
    }
}
