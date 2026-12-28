package com.example.shop.api;

public record OrderView(
        String id,
        String sku,
        int quantity) {
}
