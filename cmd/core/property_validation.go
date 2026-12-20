package main

import (
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var labelColor = regexp.MustCompile("^#[a-fA-F0-9]{6}$")

func (d boardProperties) valid() bool {
	labels := map[string]bool{}
	for _, l := range d.Labels {
		if strings.TrimSpace(l.Name) == "" || l.Name != strings.TrimSpace(l.Name) || strings.ContainsAny(l.Name, "\r\n\x00") || utf8.RuneCountInString(l.Name) > 50 || labels[l.Name] || !labelColor.MatchString(l.Color) || len(l.Description) > 4096 {
			return false
		}
		labels[l.Name] = true
	}
	fields := map[string]propertyField{}
	for _, f := range d.Fields {
		if strings.TrimSpace(f.Name) == "" || fields[f.Name].Name != "" || !slices.Contains([]string{"text", "number", "date", "url", "checkbox", "select", "multi"}, f.Kind) {
			return false
		}
		if (f.Kind == "select" || f.Kind == "multi") && len(f.Options) == 0 {
			return false
		}
		fields[f.Name] = f
	}
	for _, values := range d.Values {
		for k, v := range values {
			f, ok := fields[k]
			if !ok || len(v) > 4096 {
				return false
			}
			if v == "" {
				continue
			}
			switch f.Kind {
			case "number":
				n, e := strconv.ParseFloat(v, 64)
				if e != nil || math.IsInf(n, 0) || math.IsNaN(n) {
					return false
				}
			case "url":
				u, e := url.Parse(v)
				if e != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
					return false
				}
			case "date":
				if _, e := time.Parse("2006-01-02", v); e != nil {
					return false
				}
			case "checkbox":
				if v != "true" && v != "false" {
					return false
				}
			case "select":
				if !slices.Contains(f.Options, v) {
					return false
				}
			case "multi":
				for _, item := range strings.Split(v, "\n") {
					if !slices.Contains(f.Options, item) {
						return false
					}
				}
			}
		}
	}
	return true
}
