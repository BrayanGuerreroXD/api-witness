package com.example.greet;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class GreetingController {

    private final Greeter greeter;
    private final Auditor auditor;

    public GreetingController(Greeter greeter, Auditor auditor) {
        this.greeter = greeter;
        this.auditor = auditor;
    }

    @GetMapping("/greeting")
    public String greeting() {
        auditor.record();
        return greeter.greet();
    }
}
