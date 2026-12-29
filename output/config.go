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

package output

import (
	"fmt"
	"sort"

	"github.com/gohugoio/hugo/common/hmaps"
	"github.com/gohugoio/hugo/config"
	"github.com/gohugoio/hugo/internal/mapstruct"
	"github.com/gohugoio/hugo/media"
)

// OutputFormatConfig configures a single output format.
type OutputFormatConfig struct {
	// The MediaType string. This must be a configured media type.
	MediaType string `json:"mediaType"`

	FormatCommon `mapstructure:",squash"`
}

var defaultOutputFormat = Format{
	FormatCommon: FormatCommon{
		BaseName: "index",
		Rel:      "alternate",
	},
}

func DecodeConfig(mediaTypes media.Types, in any) (*config.ConfigNamespace[map[string]OutputFormatConfig, Formats], error) {
	buildConfig := func(in any) (Formats, any, error) {
		f := make(Formats, len(DefaultFormats))
		copy(f, DefaultFormats)
		for i := range f {
			// The project may have changed the built-in media types.
			f[i].MediaType = mediaTypes.Resolve(f[i].MediaType)
		}
		if in != nil {
			m, err := hmaps.ToStringMapE(in)
			if err != nil {
				return nil, nil, fmt.Errorf("failed convert config to map: %s", err)
			}
			m = hmaps.CleanConfigStringMap(m)

			for k, v := range m {
				found := false
				for i, vv := range f {
					// Both are lower case.
					if k == vv.Name {
						// Merge it with the existing
						if err := decode(mediaTypes, v, &f[i]); err != nil {
							return f, nil, err
						}
						found = true
					}
				}
				if found {
					continue
				}

				newOutFormat := defaultOutputFormat
				if err := decode(mediaTypes, v, &newOutFormat); err != nil {
					return f, nil, err
				}
				newOutFormat.Name = k

				f = append(f, newOutFormat)

			}
		}

		// Also format is a map for documentation purposes.
		docm := make(map[string]OutputFormatConfig, len(f))
		for _, ff := range f {
			docm[ff.Name] = OutputFormatConfig{
				MediaType:    ff.MediaType.Type,
				FormatCommon: ff.FormatCommon,
			}
		}

		sort.Sort(f)
		return f, docm, nil
	}

	return config.DecodeNamespace[map[string]OutputFormatConfig](in, buildConfig)
}

// decode decodes input on top of the values in output.
func decode(mediaTypes media.Types, input any, output *Format) error {
	// Leave MediaType empty so we only look it up if it's set in input.
	conf := OutputFormatConfig{FormatCommon: output.FormatCommon}

	if _, err := mapstruct.DecodeInto(input, &conf); err != nil {
		return fmt.Errorf("failed to decode output format configuration: %w", err)
	}

	if conf.MediaType != "" {
		mediaType, found := mediaTypes.GetByType(conf.MediaType)
		if !found {
			return fmt.Errorf("failed to decode output format configuration: media type %q not found", conf.MediaType)
		}
		output.MediaType = mediaType
	}

	output.FormatCommon = conf.FormatCommon

	return nil
}
