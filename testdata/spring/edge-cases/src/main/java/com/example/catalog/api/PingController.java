package com.example.catalog.api;

import com.vendor.health.PingApi;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class PingController implements PingApi {

    @Override
    public String ping() {
        return "pong";
    }
}
