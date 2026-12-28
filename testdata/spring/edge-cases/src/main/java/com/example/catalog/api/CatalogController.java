package com.example.catalog.api;

import java.util.List;

import com.example.catalog.model.ItemDto;
import com.example.catalog.support.CatalogService;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestMethod;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping(ApiPaths.CATALOG)
@RequiredArgsConstructor
public class CatalogController {

    private final CatalogService catalogService;

    @GetMapping({"/items", "/products"})
    public List<ItemDto> list() {
        return catalogService.findAll();
    }

    @RequestMapping(path = "/items/{sku}", method = {RequestMethod.PUT, RequestMethod.PATCH})
    public ItemDto save(
            @PathVariable String sku,
            @Valid @RequestBody ItemDto item) {
        return catalogService.save(sku, item);
    }
}
