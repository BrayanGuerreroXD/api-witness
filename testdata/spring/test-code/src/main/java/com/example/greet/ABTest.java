package com.example.greet;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class ABTest {

    @GetMapping("/experiment")
    public void experiment() {
    }
}
