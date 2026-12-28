package com.example.catalog.model;

import java.math.BigDecimal;

import com.example.catalog.support.ValidSku;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Positive;
import lombok.Data;

@Data
public class ItemDto {

    @ValidSku
    private String sku;

    @NotBlank
    private String name;

    @Positive
    private BigDecimal price;
}
