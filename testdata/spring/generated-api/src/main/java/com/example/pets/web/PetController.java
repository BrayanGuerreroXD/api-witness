package com.example.pets.web;

import com.example.pets.api.PetsApi;
import com.example.pets.model.PetDto;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api")
public class PetController implements PetsApi {

    @Override
    public ResponseEntity<PetDto> getPet(Integer petId) {
        return ResponseEntity.ok(null);
    }
}
