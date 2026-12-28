package com.example.pets.mapping;

import com.example.pets.model.PetDto;
import org.mapstruct.Mapper;

@Mapper(componentModel = "spring")
public interface PetMapper {

    PetDto toDto(String name);
}
