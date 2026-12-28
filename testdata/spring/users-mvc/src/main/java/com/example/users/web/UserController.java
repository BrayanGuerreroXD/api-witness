package com.example.users.web;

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
