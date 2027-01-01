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
	"math"
	"sort"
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

	// Width is the maximum line width in pixels.
	// Setting it also allows line breaks between CJK characters.
	Width int

	// The font size is reduced from Size down to MinSize until the text fits inside Width and Height.
	MinSize float64
	Height  int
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
	if o.Width < 0 || o.Height < 0 || o.MinSize < 0 {
		return errors.New("width, height and minsize must not be negative")
	}
	if o.MinSize > o.Size {
		return errors.New("minsize must not be greater than size")
	}
	if o.MinSize > 0 && o.Width == 0 {
		return errors.New("minsize requires width to be set")
	}
	if o.Height > 0 && o.MinSize == 0 {
		return errors.New("height requires minsize to be set")
	}
	return nil
}

func (o textOptions) textHeight(numLines, fontHeight int) int {
	return numLines*fontHeight + (numLines-1)*o.LineSpacing
}

func (o textOptions) fits(face font.Face, lines []string) bool {
	for _, line := range lines {
		if font.MeasureString(face, line).Ceil() > o.Width {
			return false
		}
	}
	if o.Height == 0 {
		return true
	}
	m := face.Metrics()
	return o.textHeight(len(lines), m.Ascent.Ceil())+m.Descent.Ceil() <= o.Height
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

	newFace := func(size float64) font.Face {
		face, err := opentype.NewFace(otf, &opentype.FaceOptions{
			Size:    size,
			DPI:     72,
			Hinting: font.HintingNone,
		})
		if err != nil {
			panic(err)
		}
		return face
	}

	text := strings.ReplaceAll(f.text, "\r", "")
	size := f.opts.Size

	if f.opts.MinSize > 0 {
		sizeAt := func(i int) float64 {
			return max(f.opts.Size-float64(i), f.opts.MinSize)
		}
		// If nothing fits, this ends up at MinSize.
		size = sizeAt(sort.Search(int(math.Ceil(f.opts.Size-f.opts.MinSize)), func(i int) bool {
			face := newFace(sizeAt(i))
			return f.opts.fits(face, wrapText(face, text, f.opts.Width))
		}))
	}

	face := newFace(size)

	d := font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(f.color),
		Face: face,
	}

	gift.New().Draw(dst, src)

	var lines []string
	if f.opts.Width > 0 {
		lines = wrapText(face, text, f.opts.Width)
	} else {
		lines = f.wrapWords(face, text, dst.Bounds().Dx()-20)
	}

	fontHeight := face.Metrics().Ascent.Ceil()

	// Total height of the text from the top of the first line to the baseline of the last line
	totalHeight := f.opts.textHeight(len(lines), fontHeight)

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
	for _, line := range lines {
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

// wrapWords is used when no width is set.
// Note that changing the output of this would not change the hash of existing images.
func (f textFilter) wrapWords(face font.Face, text string, maxWidth int) []string {
	var availableWidth int
	switch f.opts.AlignX {
	case "right":
		availableWidth = f.opts.X
	case "center":
		availableWidth = min((maxWidth-f.opts.X), f.opts.X) * 2
	case "left":
		availableWidth = maxWidth - f.opts.X
	}

	// Calculate lines, consider and include linebreaks
	finalLines := []string{}
	for line := range strings.SplitSeq(text, "\n") {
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
	return finalLines
}
