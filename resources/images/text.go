// Copyright 2021 The Hugo Authors. All rights reserved.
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
	"errors"
	"image"
	"image/color"
	"image/draw"
	"io"
	"strings"

	"github.com/gohugoio/gift"
	"github.com/gohugoio/hugo/common/hugio"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

var _ gift.Filter = (*textFilter)(nil)

// Keep these fields unexported, any exported field will be part of the filter's hash.
type textFilter struct {
	text       string
	color      color.Color
	fontSource hugio.ReadSeekCloserProvider
	opts       textOptions
}

// textOptions holds the options that can be set in images.Text, except font.
type textOptions struct {
	Color       any
	Size        float64
	X, Y        int
	AlignX      string
	AlignY      string
	LineSpacing int
}

var defaultTextOptions = textOptions{
	Size:        20,
	X:           10,
	Y:           10,
	AlignX:      "left",
	AlignY:      "top",
	LineSpacing: 2,
}

func (o textOptions) validate() error {
	switch o.AlignX {
	case "left", "center", "right":
	default:
		return errors.New("alignx must be one of left, center, right")
	}
	switch o.AlignY {
	case "top", "center", "bottom":
	default:
		return errors.New("aligny must be one of top, center, bottom")
	}
	return nil
}

func (f textFilter) Draw(dst draw.Image, src image.Image, options *gift.Options) {
	// Load and parse font
	ttf := goregular.TTF
	if f.fontSource != nil {
		rs, err := f.fontSource.ReadSeekCloser()
		if err != nil {
			panic(err)
		}
		defer rs.Close()
		ttf, err = io.ReadAll(rs)
		if err != nil {
			panic(err)
		}
	}
	otf, err := opentype.Parse(ttf)
	if err != nil {
		panic(err)
	}

	// Set font options
	face, err := opentype.NewFace(otf, &opentype.FaceOptions{
		Size:    f.opts.Size,
		DPI:     72,
		Hinting: font.HintingNone,
	})
	if err != nil {
		panic(err)
	}

	d := font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(f.color),
		Face: face,
	}

	gift.New().Draw(dst, src)

	maxWidth := dst.Bounds().Dx() - 20

	var availableWidth int
	switch f.opts.AlignX {
	case "right":
		availableWidth = f.opts.X
	case "center":
		availableWidth = min((maxWidth-f.opts.X), f.opts.X) * 2
	case "left":
		availableWidth = maxWidth - f.opts.X
	}

	fontHeight := face.Metrics().Ascent.Ceil()

	// Calculate lines, consider and include linebreaks
	finalLines := []string{}
	f.text = strings.ReplaceAll(f.text, "\r", "")
	for line := range strings.SplitSeq(f.text, "\n") {
		currentLine := ""
		// Break each line at the maximum width.
		for str := range strings.FieldsSeq(line) {
			fieldStrWidth := font.MeasureString(face, str)
			currentLineStrWidth := font.MeasureString(face, currentLine)

			if (currentLineStrWidth.Ceil() + fieldStrWidth.Ceil()) >= availableWidth {
				finalLines = append(finalLines, currentLine)
				currentLine = ""
			}
			currentLine += str + " "
		}
		finalLines = append(finalLines, currentLine)
	}
	// Total height of the text from the top of the first line to the baseline of the last line
	totalHeight := len(finalLines)*fontHeight + (len(finalLines)-1)*f.opts.LineSpacing

	// Correct y position based on font and size
	y := f.opts.Y + fontHeight
	switch f.opts.AlignY {
	case "top":
		// Do nothing
	case "center":
		y = y - totalHeight/2
	case "bottom":
		y = y - totalHeight
	}

	// Draw text line by line
	for _, line := range finalLines {
		line = strings.TrimSpace(line)
		strWidth := font.MeasureString(face, line)
		var x int
		switch f.opts.AlignX {
		case "right":
			x = f.opts.X - strWidth.Ceil()
		case "center":
			x = f.opts.X - (strWidth.Ceil() / 2)

		case "left":
			x = f.opts.X
		}
		d.Dot = fixed.P(x, y)
		d.DrawString(line)
		y = y + fontHeight + f.opts.LineSpacing
	}
}

func (f textFilter) Bounds(srcBounds image.Rectangle) image.Rectangle {
	return image.Rect(0, 0, srcBounds.Dx(), srcBounds.Dy())
}
