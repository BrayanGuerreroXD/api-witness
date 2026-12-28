package com.example.shop.service;

import com.example.shop.api.NewOrder;
import com.example.shop.api.OrderStats;
import com.example.shop.api.OrderView;
import org.springframework.stereotype.Service;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

@Service
public class OrderService {

    private final OrderStore orderStore;

    public OrderService(OrderStore orderStore) {
        this.orderStore = orderStore;
    }

    public Flux<OrderView> list(int limit) {
        return orderStore.all().take(limit);
    }

    public Mono<OrderView> find(String id) {
        return orderStore.byId(id);
    }

    public Mono<OrderView> create(NewOrder order) {
        return orderStore.insert(order.sku(), order.quantity());
    }

    public Mono<Void> cancel(String id) {
        if (orderStore.isShipped(id)) {
            throw new OrderLockedException();
        }
        return orderStore.remove(id);
    }

    public Mono<OrderStats> stats() {
        return orderStore.all().count().map(open -> new OrderStats(open));
    }
}
