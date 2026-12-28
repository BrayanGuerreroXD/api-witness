package com.example.errors.replaced;

import jakarta.validation.Valid;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class ReplacedController {

    @PostMapping("/replaced")
    public void create(
            @Valid @RequestBody ReplacedRequest request) {
        if (request.name().startsWith("x")) {
            throw new RejectedNameException();
        }
    }
}
