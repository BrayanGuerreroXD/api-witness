package com.example.catalog.support;

import java.util.List;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

import com.example.catalog.model.ItemDto;
import org.springframework.stereotype.Service;

@Service
public class CatalogService {

    private final Map<String, ItemDto> items = new ConcurrentHashMap<>();

    public List<ItemDto> findAll() {
        return List.copyOf(items.values());
    }

    public List<ItemDto> findByTenant(String tenant) {
        return List.copyOf(items.values());
    }

    public ItemDto save(String sku, ItemDto item) {
        items.put(sku, item);
        return item;
    }
}
