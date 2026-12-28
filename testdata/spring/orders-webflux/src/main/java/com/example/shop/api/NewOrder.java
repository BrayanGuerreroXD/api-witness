package com.example.shop.api;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Positive;

public record NewOrder(
        @NotBlank
        String sku,
        @Positive
        int quantity) {
}
