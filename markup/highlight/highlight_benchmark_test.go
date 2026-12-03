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

package highlight

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkHighlightEngines(b *testing.B) {
	cfg := DefaultConfig
	cfg.NoClasses = false

	for _, fixture := range []struct {
		language string
		lexer    string
		code     string
	}{
		{"go", "Go", "package pricing\n\nimport \"fmt\"\n" + benchmarkSource(200, benchmarkGoFunction)},
		{"sql", "SQL", benchmarkSource(440, benchmarkSQLQuery)},
		{"python", "Python", "from decimal import Decimal\n" + benchmarkSource(200, benchmarkPythonFunction)},
	} {
		b.Run("language="+fixture.language, func(b *testing.B) {
			if treeSitterTokens(fixture.code, fixture.lexer) == nil {
				b.Fatal("gotreesitter would fall back to Chroma")
			}
			for _, engine := range []string{"chroma", "gotreesitter"} {
				b.Run("engine="+engine, func(b *testing.B) {
					cfg := cfg
					cfg.Engine = engine
					h := New(cfg, nil)
					// Warm the tokenizer before measuring uncached HTML rendering.
					if _, err := h.Highlight(fixture.code, fixture.language, nil); err != nil {
						b.Fatal(err)
					}
					b.SetBytes(int64(len(fixture.code)))
					b.ReportAllocs()
					for b.Loop() {
						if _, err := h.Highlight(fixture.code, fixture.language, nil); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		})
	}
}

func benchmarkSource(count int, format string) string {
	var b strings.Builder
	for i := range count {
		fmt.Fprintf(&b, format, i)
	}
	return b.String()
}

const benchmarkGoFunction = `
func invoice%03[1]d(items []int64, discount int64) (string, error) {
	if discount < 0 || discount > 100 {
		return "", fmt.Errorf("invalid discount: %%d", discount)
	}
	var subtotal int64
	for _, cents := range items {
		if cents < 0 {
			return "", fmt.Errorf("negative item price: %%d", cents)
		}
		subtotal += cents
	}
	total := subtotal * (100 - discount) / 100
	return fmt.Sprintf("invoice-%03[1]d: %%d cents", total), nil
}
`

const benchmarkSQLQuery = `
-- Revenue by region for account %03[1]d (integer cents).
SELECT c.region, COUNT(o.id) AS orders,
       SUM(i.quantity * i.unit_price_cents) AS revenue_cents
FROM customers AS c
JOIN orders AS o ON o.customer_id = c.id
JOIN order_items AS i ON i.order_id = o.id
WHERE c.account_id = %[1]d
  AND o.status IN ('paid', 'shipped')
  AND o.created_at >= '2025-01-01'
  AND o.created_at < '2026-01-01'
GROUP BY c.region
HAVING SUM(i.quantity * i.unit_price_cents) > 10000
ORDER BY revenue_cents DESC, c.region
LIMIT 50;
`

const benchmarkPythonFunction = `

def invoice_%03[1]d(items: list[Decimal], discount: Decimal) -> str:
    """Return a currency label for a completed invoice."""
    if not Decimal("0") <= discount <= Decimal("1"):
        raise ValueError(f"invalid discount: {discount}")
    subtotal = sum(items, Decimal("0"))
    total = (subtotal * (1 - discount)).quantize(Decimal("0.01"))
    return f"invoice-%03[1]d: {total:.2f}"
`
