package com.example.users.web.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

public record AddressRequest(
        @NotBlank
        String street,
        @NotBlank
        @Size(max = 60)
        String city) {
}
