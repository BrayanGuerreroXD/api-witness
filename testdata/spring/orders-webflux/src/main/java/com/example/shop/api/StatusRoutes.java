package com.example.shop.api;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.web.reactive.function.server.RouterFunction;
import org.springframework.web.reactive.function.server.RouterFunctions;
import org.springframework.web.reactive.function.server.ServerResponse;

@Configuration
public class StatusRoutes {

    @Bean
    public RouterFunction<ServerResponse> statusRouter() {
        return RouterFunctions.route()
                .GET("/status", request -> ServerResponse.ok().bodyValue("up"))
                .build();
    }
}
