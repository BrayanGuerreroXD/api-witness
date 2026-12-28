package com.example.shop.api;

import com.example.shop.service.OrderService;
import org.springframework.stereotype.Controller;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.ResponseBody;
import reactor.core.publisher.Mono;

@Controller
@ResponseBody
public class StatsController {

    private final OrderService orderService;

    public StatsController(OrderService orderService) {
        this.orderService = orderService;
    }

    @GetMapping("/stats")
    public Mono<OrderStats> stats() {
        return orderService.stats();
    }
}
