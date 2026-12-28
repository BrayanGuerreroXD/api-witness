package com.example.users.web.dto;

import java.util.List;

public record PageResponse<T>(
        List<T> items,
        int page,
        long total) {
}
