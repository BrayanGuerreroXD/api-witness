package com.example.clinic.web;

import com.example.clinic.dao.PetDao;
import com.example.clinic.xml.VisitMapper;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class PetController {

    private final PetDao petDao;
    private final VisitMapper visitMapper;

    public PetController(PetDao petDao, VisitMapper visitMapper) {
        this.petDao = petDao;
        this.visitMapper = visitMapper;
    }

    @GetMapping("/owners/*/pets/{petId}/*")
    public void pet(
            @PathVariable int petId) {
        petDao.touch();
        visitMapper.touch();
    }

    @GetMapping("/files/**")
    public void files() {
    }
}
