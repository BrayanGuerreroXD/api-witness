package com.example.catalog.api;

import java.util.List;

import com.example.catalog.model.ItemDto;
import com.example.catalog.support.CatalogService;
import com.example.catalog.support.CurrentTenant;
import com.example.catalog.support.Tenant;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequiredArgsConstructor
public class TenantController {

    private final CatalogService catalogService;

    @GetMapping("/api/tenant/items")
    public List<ItemDto> items(@CurrentTenant Tenant tenant) {
        return catalogService.findByTenant(tenant.id());
    }
}
