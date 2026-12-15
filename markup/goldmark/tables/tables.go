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

package tables

import (
	"io"

	"github.com/gohugoio/hugo/common/herrors"
	"github.com/gohugoio/hugo/common/types/hstring"
	"github.com/gohugoio/hugo/markup/converter/hooks"
	"github.com/gohugoio/hugo/markup/goldmark/internal/render"
	"github.com/gohugoio/hugo/markup/internal/attributes"
	"github.com/yuin/goldmark/v2/ast"
	gast "github.com/yuin/goldmark/v2/extension/ast"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
)

type (
	ext          struct{}
	htmlRenderer struct{}
)

// New returns a goldmark v2 HTML renderer extension for tables.
func New() html.Extension {
	return &ext{}
}

func (e *ext) RendererOptions(*html.Config) []html.Option {
	r := &htmlRenderer{}
	return []html.Option{
		html.WithNodeRenderer(gast.KindTable, html.NodeRendererFunc(r.renderTable)),
		html.WithNodeRenderer(gast.KindTableHeader, html.NodeRendererFunc(r.renderHeaderOrRow)),
		html.WithNodeRenderer(gast.KindTableRow, html.NodeRendererFunc(r.renderHeaderOrRow)),
		html.WithNodeRenderer(gast.KindTableCell, html.NodeRendererFunc(r.renderCell)),
		// The table body is collected by the table render hook.
		html.WithNodeRenderer(gast.KindTableBody, html.NodeRendererFunc(func(io.Writer, []byte, ast.Node, bool, renderer.Context) (ast.WalkStatus, error) {
			return ast.WalkContinue, nil
		})),
	}
}

func (r *htmlRenderer) renderTable(w io.Writer, source []byte, n ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
	ctx := w.(*render.Context)
	if entering {
		// This will be modified below.
		table := &hooks.Table{}
		ctx.PushValue(gast.KindTable, table)
		return ast.WalkContinue, nil
	}

	v := ctx.PopValue(gast.KindTable)
	if v == nil {
		panic("table not found")
	}

	table := v.(*hooks.Table)

	renderer := ctx.RenderContext().GetRenderer(hooks.TableRendererType, nil)
	if renderer == nil {
		panic("table hook renderer not found")
	}

	ordinal := ctx.GetAndIncrementOrdinal(gast.KindTable)

	tctx := tableContext{
		BaseContext:      render.NewBaseContext(ctx, renderer, n, source, ordinal),
		AttributesHolder: attributes.New(source, n.Attributes(), attributes.AttributesOwnerGeneral),
		tHead:            table.THead,
		tBody:            table.TBody,
	}

	cr := renderer.(hooks.TableRenderer)

	err := cr.RenderTable(
		ctx.RenderContext().Ctx,
		ctx,
		tctx,
	)
	if err != nil {
		return ast.WalkContinue, herrors.NewFileErrorFromPos(err, tctx.Position())
	}

	return ast.WalkContinue, nil
}

func (r *htmlRenderer) peekTable(ctx *render.Context) *hooks.Table {
	v := ctx.PeekValue(gast.KindTable)
	if v == nil {
		panic("table not found")
	}
	return v.(*hooks.Table)
}

func (r *htmlRenderer) renderCell(w io.Writer, source []byte, node ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
	ctx := w.(*render.Context)

	if entering {
		// Store the current pos so we can capture the rendered text.
		ctx.PushPos(ctx.Buffer.Len())
		return ast.WalkContinue, nil
	}

	n := node.(*gast.TableCell)

	text := ctx.PopRenderedString()

	table := r.peekTable(ctx)

	var alignment string
	switch n.Alignment {
	case gast.AlignLeft:
		alignment = "left"
	case gast.AlignRight:
		alignment = "right"
	case gast.AlignCenter:
		alignment = "center"
	default:
		alignment = ""
	}

	cell := hooks.TableCell{Text: hstring.HTML(text), Alignment: alignment}

	if node.Parent().Kind() == gast.KindTableHeader {
		table.THead[len(table.THead)-1] = append(table.THead[len(table.THead)-1], cell)
	} else {
		table.TBody[len(table.TBody)-1] = append(table.TBody[len(table.TBody)-1], cell)
	}

	return ast.WalkContinue, nil
}

func (r *htmlRenderer) renderHeaderOrRow(w io.Writer, source []byte, n ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
	ctx := w.(*render.Context)
	table := r.peekTable(ctx)
	if entering {
		if n.Kind() == gast.KindTableHeader {
			table.THead = append(table.THead, hooks.TableRow{})
		} else {
			table.TBody = append(table.TBody, hooks.TableRow{})
		}
		return ast.WalkContinue, nil
	}

	return ast.WalkContinue, nil
}

type tableContext struct {
	hooks.BaseContext
	*attributes.AttributesHolder

	tHead []hooks.TableRow
	tBody []hooks.TableRow
}

func (c tableContext) THead() []hooks.TableRow {
	return c.tHead
}

func (c tableContext) TBody() []hooks.TableRow {
	return c.tBody
}
