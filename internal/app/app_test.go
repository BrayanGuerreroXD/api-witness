package app

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

func TestUnimplementedReturnsNotImplemented(t *testing.T) {
	service := reflect.TypeFor[Service]()
	impl := reflect.ValueOf(Unimplemented{})
	for i := range service.NumMethod() {
		method := service.Method(i)
		args := make([]reflect.Value, method.Type.NumIn())
		args[0] = reflect.ValueOf(context.Background())
		for j := 1; j < len(args); j++ {
			args[j] = reflect.Zero(method.Type.In(j))
		}
		out := impl.MethodByName(method.Name).Call(args)
		err, _ := out[len(out)-1].Interface().(error)
		if !errors.Is(err, Error{Code: CodeNotImplemented}) {
			t.Errorf("%s: %v", method.Name, err)
		}
	}
}

func TestErrorMatchesByCodeThroughWrapping(t *testing.T) {
	err := fmt.Errorf("save: %w", Error{Code: CodeConflict, Message: "changed"})
	var typed Error
	if !errors.As(err, &typed) || typed.Message != "changed" || !errors.Is(err, Error{Code: CodeConflict}) ||
		errors.Is(err, Error{Code: CodeNotFound}) {
		t.Errorf("matching failed for %v", err)
	}
}

func TestAC_KM_2_NoRequestAcceptsAnOrigin(t *testing.T) {
	seen := map[reflect.Type]bool{}
	var walk func(string, reflect.Type)
	walk = func(method string, typ reflect.Type) {
		if seen[typ] {
			return
		}
		seen[typ] = true
		if typ == reflect.TypeFor[Origin]() {
			t.Errorf("%s accepts an origin", method)
		}
		switch typ.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Array:
			walk(method, typ.Elem())
		case reflect.Struct:
			for i := range typ.NumField() {
				if strings.HasPrefix(typ.Field(i).Tag.Get("json"), "origin") {
					t.Errorf("%s accepts an origin key", method)
				}
				walk(method, typ.Field(i).Type)
			}
		}
	}
	service := reflect.TypeFor[Service]()
	for i := range service.NumMethod() {
		method := service.Method(i)
		for j := range method.Type.NumIn() {
			walk(method.Name, method.Type.In(j))
		}
	}
}

func TestNewFactViewComputesOriginAndLabel(t *testing.T) {
	ref := knowledge.SourceRef{Path: "A.java", StartLine: 1, EndLine: 1}
	view := NewFactView(knowledge.Fact{ID: "f", Stale: true, Evidence: []knowledge.Evidence{
		{Type: knowledge.EvidenceSource, Source: &ref},
	}})
	if view.Origin != knowledge.OriginDeclared || view.Label != LabelDeclared || !view.Stale ||
		len(view.Evidence) != 1 || view.Evidence[0].ID != "f#1" {
		t.Errorf("unexpected view: %+v", view)
	}
}
