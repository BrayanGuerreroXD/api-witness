package main

import (
	"slices"
	"testing"
)

const (
	mitText = `MIT License

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction.

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.`
	bsdText = `Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:`
	iscText = `Permission to use, copy, modify, and/or distribute this software for any
purpose with or without fee is hereby granted, provided that the above
copyright notice and this permission notice appear in all copies.`
	apacheText = `                                 Apache License
                           Version 2.0, January 2004
                        http://www.apache.org/licenses/`
	unlicenseText = `This is free and unencumbered software released into the public domain.`
	cc0Text       = `Creative Commons Legal Code

CC0 1.0 Universal`
	sqliteText = `All of the code and documentation in SQLite has been dedicated to the public
domain by the authors.`
	gplText = `                    GNU GENERAL PUBLIC LICENSE
                       Version 3, 29 June 2007`
	lgplText = `                   GNU LESSER GENERAL PUBLIC LICENSE
                       Version 3, 29 June 2007`
	agplText = `                    GNU AFFERO GENERAL PUBLIC LICENSE
                       Version 3, 19 November 2007`
	mplText     = `Mozilla Public License Version 2.0`
	advertising = `3. All advertising materials mentioning features or use of this software
   must display the following acknowledgement`
	commonsText = `"Commons Clause" License Condition v1.0`
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		want    []string
		allowed bool
	}{
		{name: "mit", text: mitText, want: []string{"MIT"}, allowed: true},
		{name: "mit in comments", text: "// " + mitText, want: []string{"MIT"}, allowed: true},
		{name: "bsd", text: bsdText, want: []string{"BSD"}, allowed: true},
		{name: "isc", text: iscText, want: []string{"ISC"}, allowed: true},
		{name: "apache", text: apacheText, want: []string{"Apache-2.0"}, allowed: true},
		{name: "unlicense", text: unlicenseText, want: []string{"Unlicense", "Public-Domain"}, allowed: true},
		{name: "cc0", text: cc0Text, want: []string{"CC0"}, allowed: true},
		{name: "public domain", text: sqliteText, want: []string{"Public-Domain"}, allowed: true},
		{name: "gpl", text: gplText, want: []string{"GPL"}},
		{name: "lgpl", text: lgplText, want: []string{"LGPL"}},
		{name: "agpl", text: agplText, want: []string{"AGPL"}},
		{name: "mpl", text: mplText, want: []string{"MPL"}},
		{name: "bsd with advertising clause", text: bsdText + "\n" + advertising, want: []string{"BSD", "BSD-4-Clause"}},
		{name: "apache with commons clause", text: commonsText + "\n" + apacheText, want: []string{"Apache-2.0", "Commons-Clause"}},
		{name: "unknown", text: "All rights reserved."},
		{name: "empty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classify(tt.text)
			if !slices.Equal(got, tt.want) {
				t.Errorf("classify = %q, want %q", got, tt.want)
			}
			if acceptable(got) != tt.allowed {
				t.Errorf("acceptable = %v, want %v", acceptable(got), tt.allowed)
			}
		})
	}
}
