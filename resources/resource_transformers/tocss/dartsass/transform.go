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

package dartsass

import (
	"context"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"strings"

	"github.com/gohugoio/hugo/common/hugo"
	"github.com/gohugoio/hugo/common/paths"
	"github.com/gohugoio/hugo/htesting"
	"github.com/gohugoio/hugo/identity"
	"github.com/gohugoio/hugo/media"

	"github.com/gohugoio/hugo/resources"
	"github.com/gohugoio/hugo/resources/resource"

	"github.com/gohugoio/hugo/resources/internal"
	"github.com/gohugoio/hugo/resources/resource_transformers/tocss/sass"

	"github.com/spf13/afero"

	"github.com/gohugoio/hugo/hugofs"

	"github.com/bep/godartsass/v2"
)

// Prefix for canonical URLs of stylesheets resolved in the user provided import context.
// Note: This prefix must be all lower case.
const dartSassImportContextPrefix = "hugoimportcontext:"

// Supports returns whether sass, dart-sass, or dart-sass-embedded is found in $PATH.
func Supports() bool {
	if htesting.SupportsAll() {
		return true
	}
	return hugo.DartSassBinaryName != ""
}

type transform struct {
	optsm map[string]any
	c     *Client
}

func (t *transform) Key() internal.ResourceTransformationKey {
	return internal.NewResourceTransformationKey(transformationName, t.optsm)
}

func (t *transform) Transform(ctx *resources.ResourceTransformationCtx) error {
	ctx.OutMediaType = t.c.rs.MediaTypes().Resolve(media.Builtin.CSSType)

	opts, err := decodeOptions(t.optsm)
	if err != nil {
		return err
	}

	if opts.TargetPath != "" {
		ctx.OutPath = opts.TargetPath
	} else {
		ctx.ReplaceOutPathExtension(ctx.OutMediaType.FirstSuffix.FullSuffix)
	}

	baseDir := path.Dir(ctx.SourcePath)
	filename := dartSassStdinPrefix

	if ctx.SourcePath != "" {
		filename += t.c.sfs.RealFilename(ctx.SourcePath)
	}

	var ic resource.ResourceGetter
	if opts.ImportContext != nil {
		ic = resource.NewCachedResourceGetter(opts.ImportContext)
	}

	// Dart Sass gets no load paths; the import resolver handles these so
	// all file reads go through Hugo.
	osDirs := t.c.sfs.RealDirs(baseDir)
	for _, ip := range opts.IncludePaths {
		info, err := t.c.workFs.Stat(filepath.Clean(ip))
		if err == nil {
			osDirs = append(osDirs, info.(hugofs.FileMetaInfo).Meta().Filename)
		}
	}

	args := godartsass.Args{
		URL: filename,
		ImportResolver: importResolver{
			baseDir:           baseDir,
			osDirs:            osDirs,
			c:                 t.c,
			dependencyManager: ctx.DependencyManager,
			importContext:     ic,
			ctx:               ctx.Ctx,

			vars: opts.Vars,
		},
		OutputStyle:                   godartsass.ParseOutputStyle(opts.OutputStyle),
		EnableSourceMap:               opts.EnableSourceMap,
		SourceMapIncludeSources:       opts.SourceMapIncludeSources,
		SilenceDeprecations:           opts.SilenceDeprecations,
		SilenceDependencyDeprecations: opts.SilenceDependencyDeprecations,
	}

	if ctx.InMediaType.SubType == media.Builtin.SASSType.SubType {
		args.SourceSyntax = godartsass.SourceSyntaxSASS
	}

	res, err := t.c.toCSS(args, ctx.From)
	if err != nil {
		return err
	}

	out := res.CSS

	_, err = io.WriteString(ctx.To, out)
	if err != nil {
		return err
	}

	if opts.EnableSourceMap && res.SourceMap != "" {
		if err := ctx.PublishSourceMap([]byte(res.SourceMap)); err != nil {
			return err
		}
		_, err = fmt.Fprintf(ctx.To, "\n\n/*# sourceMappingURL=%s */", path.Base(ctx.OutPath)+".map")
	}

	return err
}

type importResolver struct {
	baseDir string
	// Real dirs of baseDir and the include paths.
	osDirs            []string
	c                 *Client
	dependencyManager identity.Manager
	importContext     resource.ResourceGetter
	ctx               context.Context
	vars              map[string]any
}

func (t importResolver) CanonicalizeURL(url string) (string, error) {
	if _, ok := sass.HugoVarsSubPath(url); ok {
		return strings.ToLower(url), nil
	}

	if r := t.resolveInImportContext(url); r != nil {
		t.dependencyManager.AddIdentity(identity.FirstIdentity(r))
		return dartSassImportContextPrefix + paths.ToSlashTrimLeading(resources.InternalResourceTargetPath(r)), nil
	}

	filePath, isURL := paths.UrlStringToFilename(url)
	var (
		prevDir string
		pathDir string
		inHugo  = true
		osDirs  []string
	)
	if isURL {
		// Relative to the importing file.
		prevDir, inHugo = t.c.sfs.MakePathRelative(filepath.Dir(filePath), true)
		osDirs = []string{filepath.Dir(filePath)}
	} else {
		// Relative to the entry file or the include paths.
		prevDir = t.baseDir
		pathDir = path.Dir(url)
		osDirs = t.osDirs
	}

	_, name := filepath.Split(filePath)
	names := sassFilenames(name)
	for i, n := range names {
		names[i] = filepath.Join(pathDir, n)
	}

	if inHugo {
		// Pick the first match.
		for _, n := range names {
			filenameToCheck := filepath.Join(prevDir, n)
			fi, err := t.c.sfs.Fs.Stat(filenameToCheck)
			if err == nil && !fi.IsDir() {
				if fim, ok := fi.(hugofs.FileMetaInfo); ok {
					t.dependencyManager.AddIdentity(identity.CleanStringIdentity(filenameToCheck))
					return "file://" + filepath.ToSlash(fim.Meta().Filename), nil
				}
			}
		}
	}

	// Not found in Hugo's file systems. Dart Sass gets no load paths of its own, so
	// this is the only way to reach the include paths and files hidden from Hugo's file
	// systems (e.g. symlinks); FindFile keeps it inside the allowed paths.
	filename, err := sass.FindFile(t.c.rs.ExecHelper, osDirs, names)
	if err != nil || filename == "" {
		return "", err
	}
	return "file://" + filepath.ToSlash(filename), nil
}

// sassFilenames returns the filenames to check, in order, when importing name,
// which is empty for imports with a trailing slash (e.g. "foo/").
func sassFilenames(name string) []string {
	var names []string
	if name != "" {
		base := strings.TrimPrefix(name, "_")
		if strings.Contains(name, ".") {
			names = append(names, "_"+base, base)
			switch path.Ext(name) {
			case ".scss", ".sass", ".css":
				return names
			}
		}
		for _, ext := range []string{".scss", ".sass", ".css"} {
			names = append(names, "_"+base+ext)
			if base == name {
				names = append(names, base+ext)
			}
		}
	}
	for _, index := range []string{
		"_index.scss", "_index.sass",
		"index.scss", "index.sass",
		"_index.css", "index.css",
	} {
		names = append(names, path.Join(name, index))
	}
	return names
}

// resolveInImportContext resolves url in the user provided import context, if any,
// using the same filenames as for the file system.
func (t importResolver) resolveInImportContext(url string) resource.Resource {
	if t.importContext == nil {
		return nil
	}
	url = strings.TrimPrefix(url, dartSassImportContextPrefix)
	if r := t.importContext.Get(url); r != nil {
		return r
	}
	dir, name := path.Split(url)
	for _, n := range sassFilenames(name) {
		if r := t.importContext.Get(path.Join(dir, n)); r != nil {
			return r
		}
	}
	return nil
}

func (t importResolver) Load(url string) (godartsass.Import, error) {
	if subPath, ok := sass.HugoVarsSubPath(url); ok {
		return godartsass.Import{
			Content: sass.CreateVarsStyleSheet(sass.ResolveVars(t.vars, subPath)),
		}, nil
	}

	if strings.HasPrefix(url, dartSassImportContextPrefix) {
		r := t.resolveInImportContext(url)
		if r == nil {
			return godartsass.Import{}, fmt.Errorf("could not find %q in the import context", url)
		}
		content, err := resources.InternalResourceSourceContent(t.ctx, r)
		return godartsass.Import{Content: content, SourceSyntax: sassSourceSyntax(url)}, err
	}

	filename, _ := paths.UrlStringToFilename(url)
	b, err := afero.ReadFile(hugofs.Os, filename)

	return godartsass.Import{Content: string(b), SourceSyntax: sassSourceSyntax(filename)}, err
}

func sassSourceSyntax(name string) godartsass.SourceSyntax {
	switch {
	case strings.HasSuffix(name, ".sass"):
		return godartsass.SourceSyntaxSASS
	case strings.HasSuffix(name, ".css"):
		return godartsass.SourceSyntaxCSS
	default:
		return godartsass.SourceSyntaxSCSS
	}
}
