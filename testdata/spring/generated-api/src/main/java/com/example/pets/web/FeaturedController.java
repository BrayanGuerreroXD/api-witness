package com.example.pets.web;

import com.example.pets.mapping.PetMapper;
import com.example.pets.model.PetDto;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class FeaturedController {

    private final PetMapper petMapper;

    public FeaturedController(PetMapper petMapper) {
        this.petMapper = petMapper;
    }

    @GetMapping("/featured")
    public PetDto featured() {
        return petMapper.toDto("Rex");
    }
}
