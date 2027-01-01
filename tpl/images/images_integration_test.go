// Copyright 2024 The Hugo Authors. All rights reserved.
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

package images_test

import (
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/hugolib"
	"github.com/gohugoio/hugo/resources/images/imagetesting"
)

func TestImageConfigFromModule(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = 'http://example.com/'
theme = ["mytheme"]
-- static/images/pixel1.png --
iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==
-- themes/mytheme/static/images/pixel2.png --
iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==
-- layouts/home.html --
{{ $path := "static/images/pixel1.png" }}
fileExists OK: {{ fileExists $path }}|
imageConfig OK: {{ (imageConfig $path).Width }}|
{{ $path2 := "static/images/pixel2.png" }}
fileExists2 OK: {{ fileExists $path2 }}|
imageConfig2 OK: {{ (imageConfig $path2).Width }}|

  `

	b := hugolib.Test(t, files)

	b.AssertFileContent("public/index.html", `
fileExists OK: true|
imageConfig OK: 1|
fileExists2 OK: true|
imageConfig2 OK: 1|
`)
}

func TestQR(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['page','rss','section','sitemap','taxonomy','term']
-- layouts/home.html --
{{- $text := "https://gohugo.io" }}
{{- $optionMaps := slice
    (dict)
    (dict "level" "medium")
    (dict "level" "medium" "scale" 4)
    (dict "level" "low" "scale" 2)
    (dict "level" "medium" "scale" 3)
    (dict "level" "quartile" "scale" 5)
    (dict "level" "high" "scale" 6)
    (dict "level" "high" "scale" 6 "targetDir" "foo/bar")
    (dict "bgColor" "")
    (dict "bgColor" "#ffffff00")
    (dict "fgColor" "#000080")
    (dict "fgColor" "#000080" "bgColor" "#ffffff00")
}}
{{- range $k, $opts := $optionMaps }}
    {{- with images.QR $text $opts }}
<img data-id="{{ $k }}" data-img-hash="{{ .Content | hash.XxHash }}" data-level="{{ $opts.level }}" data-scale="{{ $opts.scale }}" data-targetDir="{{ $opts.targetDir }}" data-fgColor="{{ $opts.fgColor }}" data-bgColor="{{ $opts.bgColor }}" src="{{ .RelPermalink }}">
    {{- end }}
{{- end }}
`

	b := hugolib.Test(t, files)
	b.AssertFileContent(
		"public/index.html",
		`<img data-id="0" data-img-hash="6ccacf8056c41475" data-level="" data-scale="" data-targetDir="" data-fgColor="" data-bgColor="" src="/qr_f743b395352b685.png">`,
		`<img data-id="1" data-img-hash="6ccacf8056c41475" data-level="medium" data-scale="" data-targetDir="" data-fgColor="" data-bgColor="" src="/qr_43fef82f8b8a7529.png">`,
		`<img data-id="2" data-img-hash="6ccacf8056c41475" data-level="medium" data-scale="4" data-targetDir="" data-fgColor="" data-bgColor="" src="/qr_68f7a19c2d9a2c96.png">`,
		`<img data-id="3" data-img-hash="c29338c3d105b156" data-level="low" data-scale="2" data-targetDir="" data-fgColor="" data-bgColor="" src="/qr_af88a986bc8dab16.png">`,
		`<img data-id="4" data-img-hash="8f7a639cea917b0e" data-level="medium" data-scale="3" data-targetDir="" data-fgColor="" data-bgColor="" src="/qr_4330469b6d489687.png">`,
		`<img data-id="5" data-img-hash="2d15d6dcb861b5da" data-level="quartile" data-scale="5" data-targetDir="" data-fgColor="" data-bgColor="" src="/qr_b99aad6d77809ef5.png">`,
		`<img data-id="6" data-img-hash="113c45f2c091bc4d" data-level="high" data-scale="6" data-targetDir="" data-fgColor="" data-bgColor="" src="/qr_10ac11cf56b5f005.png">`,
		`<img data-id="7" data-img-hash="113c45f2c091bc4d" data-level="high" data-scale="6" data-targetDir="foo/bar" data-fgColor="" data-bgColor="" src="/foo/bar/qr_b0b693968a7b6004.png">`,
		`<img data-id="8" data-img-hash="6ccacf8056c41475" data-level="" data-scale="" data-targetDir="" data-fgColor="" data-bgColor="" src="/qr_b18b303169857ee6.png">`,
		`<img data-id="9" data-img-hash="3d79c39776c41c73" data-level="" data-scale="" data-targetDir="" data-fgColor="" data-bgColor="#ffffff00" src="/qr_162cd678732f8c4a.png">`,
		`<img data-id="10" data-img-hash="3545d2324ee722c7" data-level="" data-scale="" data-targetDir="" data-fgColor="#000080" data-bgColor="" src="/qr_df0d8e76450bf32d.png">`,
		`<img data-id="11" data-img-hash="4771511a806b1183" data-level="" data-scale="" data-targetDir="" data-fgColor="#000080" data-bgColor="#ffffff00" src="/qr_7d2e79585cd932f.png">`,
	)

	files = strings.ReplaceAll(files, "low", "foo")

	b, err := hugolib.TestE(t, files)
	b.Assert(err.Error(), qt.Contains, "error correction level must be one of low, medium, quartile, or high")

	files = strings.ReplaceAll(files, "foo", "low")

	b, err = hugolib.TestE(t, strings.ReplaceAll(files, "#ffffff00", "#fffff"))
	b.Assert(err.Error(), qt.Contains, "invalid bgColor")

	b, err = hugolib.TestE(t, strings.ReplaceAll(files, "#000080", "#00008"))
	b.Assert(err.Error(), qt.Contains, "invalid fgColor")

	files = strings.ReplaceAll(files, "https://gohugo.io", "")

	b, err = hugolib.TestE(t, files)
	b.Assert(err.Error(), qt.Contains, "cannot encode an empty string")
}

func TestImagesGoldenFuncs(t *testing.T) {
	t.Parallel()

	if imagetesting.SkipGoldenTests {
		t.Skip("Skip golden test on this architecture")
	}

	// Will be used as the base folder for generated images.
	name := "funcs"

	files := `
-- hugo.toml --
-- assets/sunset.jpg --
sourcefilename: ../../resources/testdata/sunset.jpg

-- layouts/home.html --
Home.

{{ template "copy" (dict "name" "qr-default.png" "img" (images.QR "https://gohugo.io"))  }}
{{ template "copy" (dict "name" "qr-level-high_scale-6.png" "img" (images.QR "https://gohugo.io" (dict "level" "high" "scale" 6)))  }}
{{ template "copy" (dict "name" "qr-bgcolor-transparent.png" "img" (images.QR "https://gohugo.io" (dict "bgColor" "#ffffff00")))  }}
{{ template "copy" (dict "name" "qr-bgcolor-yellow.png" "img" (images.QR "https://gohugo.io" (dict "bgColor" "#ffff00")))  }}
{{ template "copy" (dict "name" "qr-fgcolor-navy.png" "img" (images.QR "https://gohugo.io" (dict "fgColor" "#000080")))  }}
{{ template "copy" (dict "name" "qr-fgcolor-navy_bgcolor-transparent.png" "img" (images.QR "https://gohugo.io" (dict "fgColor" "#000080" "bgColor" "#ffffff00")))  }}

{{ define "copy"}}
{{ if lt (len (path.Ext .name)) 4 }}
	{{ errorf "No extension in %q" .name }}
{{ end }}
{{ $img := .img }}
{{ $name := printf "images/%s" .name  }}
{{ with $img | resources.Copy $name }}
{{ .Publish }}
{{ end }}
{{ end }}
`

	opts := imagetesting.DefaultGoldenOpts
	opts.T = t
	opts.Name = name
	opts.Files = files

	imagetesting.RunGolden(opts)
}

func TestPNGIssue14288(t *testing.T) {
	t.Parallel()

	files := `
-- assets/qr.png --
sourcefilename: testdata/images_golden/funcs/qr-level-high_scale-6.png
-- layouts/home.html --
{{ $img := resources.Get "qr.png" }}
images.Config: {{ (images.Config "assets/qr.png").Width }}
Resize to 100x100: {{ ($img.Resize "100x100" ).Width }}
Brightnes method: {{ ($img.Filter (images.Brightness 12) ).RelPermalink }}
Brightnes func: {{ ($img | images.Filter (images.Brightness 12) ).RelPermalink }}
`

	b := hugolib.Test(t, files)
	b.AssertFileContent("public/index.html", `
images.Config: 222
Resize to 100x100: 100
Brightnes method: /qr_hu_e82a6802e23c740e.png
Brightnes func: /qr_hu_e82a6802e23c740e.png
`)
}

func TestPNGNamedWebpIssue14288(t *testing.T) {
	t.Parallel()

	files := `
-- assets/qr.webp --
sourcefilename: testdata/images_golden/funcs/qr-level-high_scale-6.png
-- layouts/home.html --
{{ $img := resources.Get "qr.webp" }}
images.Config: {{ (images.Config "assets/qr.webp").Width }}
Resize to 100x100: {{ ($img.Resize "100x100" ).Width }}
Brightnes method: {{ ($img.Filter (images.Brightness 12) ).RelPermalink }}
Brightnes func: {{ ($img | images.Filter (images.Brightness 12) ).RelPermalink }}
`

	b := hugolib.Test(t, files)
	b.AssertFileContent("public/index.html", `
images.Config: 222
Resize to 100x100: 100
Brightnes method: /qr_hu_61e637d0f762ec78.webp
Brightnes func: /qr_hu_61e637d0f762ec78.webp
`)
}

// Note that this test doesn't really reproduce the original issue,
// but keep it as a regression test for WebP decoding in general.
// TODO(bep) I fixed the failing site, but I don't really understand why it failed. But now it's Christmas.
func TestPNGIssue14295(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableLiveReload = true
-- assets/qr.png --
sourcefilename: testdata/images_golden/funcs/qr-level-high_scale-6.png
-- layouts/home.html --
{{ $img := resources.Get "qr.png" }}
{{ $img = $img.Resize "200x webp" | images.Filter (images.GaussianBlur 5) }}
Image: {{ $img.RelPermalink }}

`

	tempDir := t.TempDir()

	for range 2 {
		b := hugolib.Test(t, files, hugolib.TestOptWithConfig(func(cfg *hugolib.IntegrationTestConfig) {
			cfg.NeedsOsFS = true
			cfg.WorkingDir = tempDir
		}))
		b.AssertFileContent("public/index.html", `Image: /qr_hu_7178b50f0d0a9def.webp`)

	}
}

// Issue 15841
func TestImagesTextReuseOptions(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ["taxonomy", "term", "rss", "sitemap", "404", "section"]
-- assets/font.ttf --
sourcefilename: ../../media/testdata/resource.ttf
-- assets/sunset.jpg --
sourcefilename: ../../resources/testdata/sunset.jpg
-- data/text.toml --
Size = 24
alignX = "center"
-- content/_content.gotmpl --
{{ range seq 50 }}{{ $.AddPage (dict "path" (printf "p%d" .) "title" "P") }}{{ end }}
-- layouts/page.html --
{{ $f := images.Text .Title hugo.Data.text }}{{ hugo.Data.text.alignX }}|
-- layouts/home.html --
{{ $img := (resources.Get "sunset.jpg").Resize "100x" }}
{{ $font := resources.Get "font.ttf" }}
{{ $lower := dict "size" 24 "font" $font "color" "#ff0000" "x" 5 "aligny" "top" }}
{{ $mixed := dict "Size" 24 "Font" $font "alignX" "center" }}
{{ range slice $lower $mixed }}
{{ $r1 := $img.Filter (images.Text "T" .) }}
{{ $r2 := $img.Filter (images.Text "T" .) }}
Same: {{ eq $r1.RelPermalink $r2.RelPermalink }}|{{ $r1.RelPermalink }}|
{{ end }}
Keys: {{ range $k, $v := $mixed }}{{ $k }} {{ end }}|
{{ $r := $img.Filter (images.Text "T" (dict "foo" "bar" "size" "24")) }}Unknown: {{ $r.RelPermalink }}|
`

	b := hugolib.Test(t, files)

	// The hashes must be stable between Hugo versions, or all of these images will be processed again.
	b.AssertFileContent("public/index.html",
		"Same: true|/sunset_hu_b50d59f154df7318.jpg|",
		"Same: true|/sunset_hu_93457ecd457b36aa.jpg|",
		"Unknown: /sunset_hu_a8a662aaf6b2bb5c.jpg|",
		"Keys: Font Size alignX |",
	)
	b.AssertFileContent("public/p1/index.html", "center|")
	b.AssertFileContent("public/p50/index.html", "center|")
}

func TestImagesTextInvalidOptions(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		opts string
		want string
	}{
		{`(dict "font" (resources.Get "missing.ttf"))`, `invalid text font source`},
		{`(dict "font" "arial")`, `invalid text font source: string`},
		{`(dict "alignX" "middle")`, `alignx must be one of left, center, right`},
		{`(dict "aligny" "middle")`, `aligny must be one of top, center, bottom`},
		{`(dict "size" "big")`, `invalid text options: size: cannot convert big`},
		{`(dict "size" 1 "Size" 2)`, `invalid text options: Size: the keys "Size" and "size" set the same option`},
		{`(dict "width" -1)`, `width, height and minsize must not be negative`},
		{`(dict "width" 100 "size" 20 "minsize" 21)`, `minsize must not be greater than size`},
		{`(dict "minsize" 10)`, `minsize requires width to be set`},
		{`(dict "width" 100 "height" 100)`, `height requires minsize to be set`},
		{`"not a map"`, `invalid text options`},
	} {
		t.Run(test.want, func(t *testing.T) {
			t.Parallel()
			files := `
-- layouts/home.html --
{{ $f := images.Text "T" ` + test.opts + ` }}
`
			_, err := hugolib.TestE(t, files)
			qt.Assert(t, err, qt.ErrorMatches, `(?s).*`+test.want+`.*`)
		})
	}
}
