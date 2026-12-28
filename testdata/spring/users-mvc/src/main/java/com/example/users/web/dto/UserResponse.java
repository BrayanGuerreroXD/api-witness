package com.example.users.web.dto;

import com.example.users.domain.Role;

public record UserResponse(
        Long id,
        String name,
        String email,
        Role role) {
}
