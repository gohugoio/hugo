// Copyright 2026 The Hugo Authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package images

import (
	"fmt"
	"image"
	"image/draw"
	"time"

	"github.com/bep/imagemeta"
	"github.com/gohugoio/gift"
	"github.com/gohugoio/hugo/common/hmaps"
	"github.com/gohugoio/hugo/common/htime"
	"github.com/gohugoio/hugo/common/types"
	"github.com/gohugoio/hugo/internal/mapstruct"
	"github.com/spf13/cast"
)

var _ ImageMetaProvider = (*metaFilter)(nil)

// ImageMetaProvider provides metadata to write to the encoded image.
type ImageMetaProvider interface {
	// MergeImageMeta merges its metadata into m, overwriting existing values.
	MergeImageMeta(m *imagemeta.Meta)
}

// metaOptions holds the options that can be set in images.Meta.
type metaOptions struct {
	Copyright   string
	Creator     string
	Title       string
	Description string

	// An empty string means not set for these.
	Date      any
	Lat, Long any
}

type metaFilter struct {
	meta imagemeta.Meta
}

func newMetaFilter(v any, loc *time.Location) filter {
	if loc == nil {
		loc = time.UTC
	}

	var opts map[string]any
	if !types.IsNil(v) {
		var err error
		opts, err = hmaps.ToStringMapE(v)
		if err != nil {
			panic(fmt.Sprintf("invalid meta options: %s", err))
		}
	}

	var mo metaOptions
	info, err := mapstruct.DecodeInto(opts, &mo)
	if err != nil {
		panic(fmt.Sprintf("invalid %s", err))
	}
	if len(info.Unknown) > 0 {
		panic(fmt.Sprintf("unknown meta field %q, expected one of copyright, creator, title, description, date, lat, long", info.Unknown[0]))
	}

	m := imagemeta.Meta{
		Copyright:   mo.Copyright,
		Creator:     mo.Creator,
		Title:       mo.Title,
		Description: mo.Description,
	}

	if mo.Date != nil && mo.Date != "" {
		m.Date, err = htime.ToTimeInDefaultLocationE(mo.Date, loc)
		if err != nil {
			panic(fmt.Sprintf("invalid date: %s", err))
		}
	}

	toFloat := func(k string, v any) *float64 {
		if v == nil || v == "" {
			return nil
		}
		f, err := cast.ToFloat64E(v)
		if err != nil {
			panic(fmt.Sprintf("invalid %s: %s", k, err))
		}
		return &f
	}
	lat, long := toFloat("lat", mo.Lat), toFloat("long", mo.Long)

	if (lat == nil) != (long == nil) {
		panic("lat and long must be set together")
	}
	// Hugo's .Meta.Lat and .Meta.Long are 0 when the image has no GPS position.
	if lat != nil && (*lat != 0 || *long != 0) {
		m.LatLong = &imagemeta.LatLong{Lat: *lat, Long: *long}
	}
	if err := m.Validate(); err != nil {
		panic(err.Error())
	}

	var date string
	if !m.Date.IsZero() {
		date = m.Date.Format(time.RFC3339)
	}

	return filter{
		Options: newFilterOpts(m.Copyright, m.Creator, m.Title, m.Description, date, m.LatLong),
		Filter:  metaFilter{meta: m},
	}
}

func (f metaFilter) MergeImageMeta(m *imagemeta.Meta) {
	set := func(dst *string, src string) {
		if src != "" {
			*dst = src
		}
	}
	set(&m.Copyright, f.meta.Copyright)
	set(&m.Creator, f.meta.Creator)
	set(&m.Title, f.meta.Title)
	set(&m.Description, f.meta.Description)
	if !f.meta.Date.IsZero() {
		m.Date = f.meta.Date
	}
	if f.meta.LatLong != nil {
		m.LatLong = f.meta.LatLong
	}
}

func (f metaFilter) Draw(dst draw.Image, src image.Image, options *gift.Options) {
	panic("not supported")
}

func (f metaFilter) Bounds(srcBounds image.Rectangle) image.Rectangle {
	panic("not supported")
}
