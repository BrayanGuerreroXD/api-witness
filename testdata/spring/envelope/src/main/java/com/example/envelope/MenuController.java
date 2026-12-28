package com.example.envelope;

import java.util.List;
import java.util.Map;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class MenuController {

    @GetMapping("/tree")
    public Envelope<List<Menu>> tree() {
        return null;
    }

    @GetMapping("/grouped")
    public Envelope<Map<String, ? extends Menu[]>> grouped() {
        return null;
    }
}
