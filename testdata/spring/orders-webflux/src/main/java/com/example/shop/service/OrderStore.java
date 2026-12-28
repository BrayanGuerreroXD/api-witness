package com.example.shop.service;

import java.util.Map;
import java.util.Set;
import java.util.UUID;
import java.util.concurrent.ConcurrentHashMap;

import com.example.shop.api.OrderView;
import org.springframework.stereotype.Repository;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

@Repository
public class OrderStore {

    private final Map<String, OrderView> orders = new ConcurrentHashMap<>();
    private final Set<String> shipped = ConcurrentHashMap.newKeySet();

    public Flux<OrderView> all() {
        return Flux.fromIterable(orders.values());
    }

    public Mono<OrderView> byId(String id) {
        return Mono.justOrEmpty(orders.get(id));
    }

    public Mono<OrderView> insert(String sku, int quantity) {
        OrderView order = new OrderView(UUID.randomUUID().toString(), sku, quantity);
        orders.put(order.id(), order);
        return Mono.just(order);
    }

    public boolean isShipped(String id) {
        return shipped.contains(id);
    }

    public Mono<Void> remove(String id) {
        orders.remove(id);
        return Mono.empty();
    }
}
