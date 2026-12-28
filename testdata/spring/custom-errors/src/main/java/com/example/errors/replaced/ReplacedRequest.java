package com.example.errors.replaced;

import jakarta.validation.constraints.NotBlank;

public record ReplacedRequest(
        @NotBlank
        String name) {
}
