package com.example.envelope;

public record Envelope<T>(
        int code,
        T data) {
}
