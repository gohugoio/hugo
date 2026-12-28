//go:build amd64.v3

package imagetesting

// The golden files are created with GOAMD64=v1. From v3, the compiler may emit FMA instructions,
// which gives slightly different images. See issue 15896.
func init() {
	SkipGoldenTests = true
}
