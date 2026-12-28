package com.example.app;

import com.example.common.Order;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class OrderController {

    @GetMapping("/api/order/list")
    public Order list() {
        throw new IllegalStateException("portal only");
    }

    @GetMapping("/portal/orders")
    public Order own() {
        return null;
    }
}
