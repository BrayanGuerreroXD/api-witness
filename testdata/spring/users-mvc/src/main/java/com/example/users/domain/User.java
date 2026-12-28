package com.example.users.domain;

public record User(Long id, String name, String email, Role role) {
}
