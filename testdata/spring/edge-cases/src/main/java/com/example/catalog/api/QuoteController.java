package com.example.catalog.api;

import com.example.catalog.model.QuoteDto;
import com.example.catalog.model.QuoteRequest;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class QuoteController {

    @PostMapping("/api/quotes")
    public ResponseEntity<QuoteDto> quote(
            @RequestBody QuoteRequest request) {
        int status = request.getPriority() > 5 ? 202 : 200;
        return ResponseEntity.status(status).body(new QuoteDto(request.getSku()));
    }
}
