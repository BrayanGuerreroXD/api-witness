package com.example.errors.computed;

import jakarta.validation.Valid;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class ComputedController {

    @PostMapping("/computed")
    public void create(
            @Valid @RequestBody ComputedRequest request) {
    }
}
