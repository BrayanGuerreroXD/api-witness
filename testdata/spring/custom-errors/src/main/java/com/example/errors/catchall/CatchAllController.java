package com.example.errors.catchall;

import jakarta.validation.Valid;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class CatchAllController {

    @PostMapping("/catch-all")
    public void create(
            @Valid @RequestBody CatchAllRequest request) {
    }
}
