// Verbatim copies of testdata/spring/users-mvc, checked by fixtures.test.ts.

/** Source text of the fixture project by path relative to its root. */
export const sources: Record<string, string> = {
  "src/main/java/com/example/users/web/UserController.java": `package com.example.users.web;

import java.util.List;

import com.example.users.domain.User;
import com.example.users.service.UserService;
import com.example.users.web.dto.CreateUserRequest;
import com.example.users.web.dto.PageResponse;
import com.example.users.web.dto.UpdateUserRequest;
import com.example.users.web.dto.UserResponse;
import jakarta.validation.Valid;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.ResponseStatus;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.server.ResponseStatusException;

@RestController
@RequestMapping("/users")
public class UserController {

    private final UserService userService;

    public UserController(UserService userService) {
        this.userService = userService;
    }

    @GetMapping
    public PageResponse<UserResponse> list(
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "20") int size) {
        List<User> users = userService.list();
        List<UserResponse> items = users.stream()
                .skip((long) page * size)
                .limit(size)
                .map(user -> new UserResponse(user.id(), user.name(), user.email(), user.role()))
                .toList();
        return new PageResponse<>(items, page, users.size());
    }

    @PostMapping
    @ResponseStatus(HttpStatus.CREATED)
    public UserResponse create(
            @Valid @RequestBody CreateUserRequest request) {
        User user = userService.register(request);
        return new UserResponse(user.id(), user.name(), user.email(), user.role());
    }

    @GetMapping("/{id}")
    public UserResponse get(
            @PathVariable Long id) {
        User user = userService.find(id)
                .orElseThrow(() -> new ResponseStatusException(HttpStatus.NOT_FOUND, "user not found"));
        return new UserResponse(user.id(), user.name(), user.email(), user.role());
    }

    @PutMapping("/{id}")
    public UserResponse update(
            @PathVariable Long id,
            @Valid @RequestBody UpdateUserRequest request) {
        User current = userService.find(id)
                .orElseThrow(() -> new ResponseStatusException(HttpStatus.NOT_FOUND, "user not found"));
        User user = userService.update(current, request);
        return new UserResponse(user.id(), user.name(), user.email(), user.role());
    }

    @DeleteMapping("/{id}")
    @ResponseStatus(HttpStatus.NO_CONTENT)
    public void delete(
            @PathVariable Long id) {
        User user = userService.find(id)
                .orElseThrow(() -> new ResponseStatusException(HttpStatus.NOT_FOUND, "user not found"));
        userService.delete(user);
    }
}
`,
  "src/main/java/com/example/users/web/ApiExceptionHandler.java": `package com.example.users.web;

import com.example.users.domain.DuplicateEmailException;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.ResponseStatus;
import org.springframework.web.bind.annotation.RestControllerAdvice;

@RestControllerAdvice
public class ApiExceptionHandler {

    @ExceptionHandler(DuplicateEmailException.class)
    @ResponseStatus(HttpStatus.CONFLICT)
    public void duplicateEmail() {
    }
}
`,
  "src/main/java/com/example/users/web/dto/CreateUserRequest.java": `package com.example.users.web.dto;

import com.example.users.domain.Role;
import jakarta.validation.Valid;
import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Size;

public record CreateUserRequest(
        @NotBlank
        @Size(min = 2, max = 100)
        String name,
        @NotBlank
        @Email
        String email,
        @NotNull
        Role role,
        @Valid
        AddressRequest address) {
}
`,
  "src/main/java/com/example/users/web/dto/UpdateUserRequest.java": `package com.example.users.web.dto;

import com.example.users.domain.Role;
import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Size;

public class UpdateUserRequest {

    @NotBlank
    @Size(min = 2, max = 100)
    private String name;

    @NotBlank
    @Email
    private String email;

    @NotNull
    private Role role;

    public String getName() {
        return name;
    }

    public void setName(String name) {
        this.name = name;
    }

    public String getEmail() {
        return email;
    }

    public void setEmail(String email) {
        this.email = email;
    }

    public Role getRole() {
        return role;
    }

    public void setRole(Role role) {
        this.role = role;
    }
}
`,
  "src/main/java/com/example/users/web/dto/AddressRequest.java": `package com.example.users.web.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

public record AddressRequest(
        @NotBlank
        String street,
        @NotBlank
        @Size(max = 60)
        String city) {
}
`,
  "src/main/java/com/example/users/web/dto/UserResponse.java": `package com.example.users.web.dto;

import com.example.users.domain.Role;

public record UserResponse(
        Long id,
        String name,
        String email,
        Role role) {
}
`,
  "src/main/java/com/example/users/web/dto/PageResponse.java": `package com.example.users.web.dto;

import java.util.List;

public record PageResponse<T>(
        List<T> items,
        int page,
        long total) {
}
`,
  "src/main/java/com/example/users/service/UserService.java": `package com.example.users.service;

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
`,
  "src/main/java/com/example/users/repository/UserRepository.java": `package com.example.users.repository;

import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.concurrent.ConcurrentSkipListMap;
import java.util.concurrent.atomic.AtomicLong;

import com.example.users.domain.User;
import org.springframework.stereotype.Repository;

@Repository
public class UserRepository {

    private final Map<Long, User> users = new ConcurrentSkipListMap<>();
    private final AtomicLong sequence = new AtomicLong();

    public List<User> findAll() {
        return List.copyOf(users.values());
    }

    public Optional<User> findById(Long id) {
        return Optional.ofNullable(users.get(id));
    }

    public Optional<User> findByEmail(String email) {
        return users.values().stream()
                .filter(user -> user.email().equalsIgnoreCase(email))
                .findFirst();
    }

    public boolean existsByEmail(String email) {
        return users.values().stream().anyMatch(user -> user.email().equalsIgnoreCase(email));
    }

    public User save(User user) {
        Long id = user.id() != null ? user.id() : sequence.incrementAndGet();
        User stored = new User(id, user.name(), user.email(), user.role());
        users.put(id, stored);
        return stored;
    }

    public void delete(Long id) {
        users.remove(id);
    }
}
`,
  "src/main/java/com/example/users/domain/Role.java": `package com.example.users.domain;

public enum Role {
    ADMIN,
    MEMBER
}
`,
};
