package com.example.errors.catchall;

import jakarta.validation.constraints.NotBlank;

public record CatchAllRequest(
        @NotBlank
        String name) {
}
