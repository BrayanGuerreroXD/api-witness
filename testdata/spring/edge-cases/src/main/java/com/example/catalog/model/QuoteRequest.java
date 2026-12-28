package com.example.catalog.model;

import lombok.Data;

@Data
public class QuoteRequest {

    private String sku;

    private int priority;
}
