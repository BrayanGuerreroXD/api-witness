package syntax

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
)

const springSource = `package demo;

import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/users")
public class UserController {
    public record CreateUser(@NotBlank String name, @Email String email) {}

    @PostMapping
    public Mono<ResponseEntity<UserDto>> create(@Valid @RequestBody CreateUser body) {
        return service.create(body).map(ResponseEntity::ok);
    }

    @GetMapping("/{id}")
    public Mono<ResponseEntity<UserDto>> get(@PathVariable Long id) {
        return service.find(id);
    }
}
`

const fastAPISource = `from typing import Annotated

from fastapi import APIRouter, Query
from pydantic import BaseModel, Field

router = APIRouter(prefix="/items")


class Item(BaseModel):
    name: str = Field(min_length=1)
    price: float


@router.get("/")
async def list_items(limit: Annotated[int, Query(le=100)] = 10):
    return []


@router.post("/", status_code=201)
async def create_item(item: Item):
    return item
`

const nestSource = `import { Body, Controller, Get, Param, Post } from '@nestjs/common';

export class CreateCatDto {
  @IsString()
  name: string;
}

@Controller('cats')
export class CatsController {
  constructor(private readonly cats: CatsService) {}

  @Post()
  create(@Body() dto: CreateCatDto): Promise<Cat> {
    return this.cats.create(dto);
  }

  @Get(':id')
  findOne(@Param('id') id: string) {
    return this.cats.findOne(id);
  }
}
`

const expressSource = `const express = require('express');
const { z } = require('zod');

const router = express.Router();

const User = z.object({
  name: z.string().min(1),
});

router.get('/users/:id', (req, res) => {
  res.status(200).json({});
});

router.post('/users', (req, res) => {
  const user = User.parse(req.body);
  res.sendStatus(201);
});

module.exports = router;
`

const tsxSource = `import React from 'react';

export function Badge({ label }: { label: string }) {
  return <span className="badge">{label}</span>;
}
`

// describe renders matches as "name=text@line" so tests can compare them.
func describe(matches []Match) []string {
	var out []string
	for _, m := range matches {
		var names []string
		for name := range m.Captures {
			names = append(names, name)
		}
		slices.Sort(names)
		var parts []string
		for _, name := range names {
			for _, n := range m.Captures[name] {
				parts = append(parts, fmt.Sprintf("%s=%s@%d", name, n.Text(), n.Range().StartLine))
			}
		}
		out = append(out, strings.Join(parts, " "))
	}
	return out
}

func TestAC_RD_1_FrameworkCaptures(t *testing.T) {
	tests := []struct {
		name  string
		lang  Language
		src   string
		query string
		want  []string
	}{
		{
			name: "spring mappings", lang: Java, src: springSource,
			query: `(method_declaration (modifiers (marker_annotation name: (identifier) @ann)) type: (generic_type) @type name: (identifier) @name)
(method_declaration (modifiers (annotation name: (identifier) @ann arguments: (annotation_argument_list (string_literal) @path))) type: (generic_type) @type name: (identifier) @name)`,
			want: []string{
				"ann=PostMapping@10 name=create@11 type=Mono<ResponseEntity<UserDto>>@11",
				`ann=GetMapping@15 name=get@16 path="/{id}"@15 type=Mono<ResponseEntity<UserDto>>@16`,
			},
		},
		{
			name: "spring record", lang: Java, src: springSource,
			query: `(record_declaration name: (identifier) @record parameters: (formal_parameters (formal_parameter name: (identifier) @field)))`,
			want:  []string{"field=name@8 record=CreateUser@8", "field=email@8 record=CreateUser@8"},
		},
		{
			name: "fastapi routes", lang: Python, src: fastAPISource,
			query: `(decorated_definition (decorator (call function: (attribute attribute: (identifier) @method) arguments: (argument_list . (string) @path))) definition: (function_definition name: (identifier) @name))`,
			want: []string{
				`method=get@14 name=list_items@15 path="/"@14`,
				`method=post@19 name=create_item@20 path="/"@19`,
			},
		},
		{
			name: "fastapi model and annotated", lang: Python, src: fastAPISource,
			query: `(class_definition name: (identifier) @model superclasses: (argument_list (identifier) @base))
((generic_type (identifier) @wrapper) (#eq? @wrapper "Annotated"))`,
			want: []string{"base=BaseModel@9 model=Item@9", "wrapper=Annotated@15"},
		},
		{
			name: "nestjs decorators", lang: TypeScript, src: nestSource,
			query: `(decorator (call_expression function: (identifier) @decorator))`,
			want: []string{
				"decorator=IsString@4", "decorator=Controller@8", "decorator=Post@12",
				"decorator=Body@13", "decorator=Get@17", "decorator=Param@18",
			},
		},
		{
			name: "nestjs dto", lang: TypeScript, src: nestSource,
			query: `(class_declaration name: (type_identifier) @class body: (class_body (public_field_definition name: (property_identifier) @field type: (type_annotation) @type)))`,
			want:  []string{"class=CreateCatDto@3 field=name@5 type=: string@5"},
		},
		{
			name: "express routes", lang: JavaScript, src: expressSource,
			query: `(call_expression function: (member_expression object: (identifier) @object property: (property_identifier) @method) arguments: (arguments . (string) @path) (#eq? @object "router"))`,
			want: []string{
				"method=get@10 object=router@10 path='/users/:id'@10",
				"method=post@14 object=router@14 path='/users'@14",
			},
		},
		{
			name: "express zod schema", lang: JavaScript, src: expressSource,
			query: `(variable_declarator name: (identifier) @schema value: (call_expression function: (member_expression object: (identifier) @lib property: (property_identifier) @kind)) (#eq? @lib "z"))`,
			want:  []string{"kind=object@6 lib=z@6 schema=User@6"},
		},
		{
			name: "tsx element", lang: TSX, src: tsxSource,
			query: `(jsx_opening_element name: (identifier) @tag)`,
			want:  []string{"tag=span@4"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree := mustParse(t, tt.lang, tt.src)
			if tree.HasErrors() {
				t.Fatalf("unexpected syntax errors: %v", tree.Errors())
			}
			if got := describe(mustCompile(t, tt.lang, tt.query).Matches(tree)); !slices.Equal(got, tt.want) {
				t.Errorf("matches:\n got %q\nwant %q", got, tt.want)
			}
		})
	}
}

func mustParse(t *testing.T, lang Language, src string) *Tree {
	t.Helper()
	tree, err := Parse(context.Background(), lang, []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	t.Cleanup(tree.Close)
	return tree
}

func mustCompile(t *testing.T, lang Language, source string) *Query {
	t.Helper()
	q, err := Compile(lang, source)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	return q
}
