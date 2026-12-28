package com.example.errors.computed;

import jakarta.validation.constraints.NotBlank;

public record ComputedRequest(
        @NotBlank
        String name) {
}
