// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package pdf_generator

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jbowtie/ratago/xslt"
	"github.com/moov-io/1120x/pkg/irs_990"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPdfGenerator(t *testing.T) {
	InputXML, err := os.ReadFile(filepath.Join("..", "..", "test", "testdata", "irs990_return.xml"))
	assert.Equal(t, nil, err)

	// 1. create tax return
	rInstance, err := CreateReturn(InputXML)
	assert.Equal(t, nil, err)
	assert.NotNil(t, rInstance)

	// 2. create return form
	form, err := CreateReturnForm(rInstance)
	assert.Equal(t, nil, err)
	assert.NotNil(t, form)

	// 3. create html and pdf using xsltproc
	_, err = GetHtmlGenerator(form, nil, "")
	assert.Equal(t, nil, err)

	params := XMLParameters{}
	generator, err := GetHtmlGenerator(form, &params, GeneratorApplicationMode)
	assert.Equal(t, nil, err)
	assert.NotNil(t, generator)

	documentCnt := len(generator.GetDocuments())
	htmls, err := generator.GenerateHtml()
	assert.Equal(t, nil, err)
	assert.Equal(t, documentCnt, len(htmls))

	pdfs, err := generator.GeneratePDF(htmls)
	assert.Equal(t, nil, err)
	assert.Equal(t, documentCnt, len(pdfs))

	// 4. create html and pdf using ratago/xslt
	generator, err = GetHtmlGenerator(form, &params, GeneratorPackageMode)
	assert.Equal(t, nil, err)
	assert.NotNil(t, generator)

	htmls, err = generator.GenerateHtml()
	assert.Equal(t, nil, err)
	assert.Equal(t, documentCnt, len(htmls))

	pdfs, err = generator.GeneratePDF(htmls)
	assert.Equal(t, nil, err)
	assert.Equal(t, documentCnt, len(pdfs))
}

func TestUnusedStructs(t *testing.T) {
	InputXML, err := os.ReadFile(filepath.Join("..", "..", "test", "testdata", "irs990_invalid_return.xml"))
	assert.Equal(t, nil, err)

	_, err = CreateReturn([]byte("test"))
	assert.NotNil(t, err)

	_, err = CreateReturn(InputXML)
	assert.NotNil(t, err)

	r := &irs_990.Return{}
	_, err = CreateReturnForm(r)
	assert.NotNil(t, err)

	doc := XMLDocument{}
	_, err = runHtmlConvert(doc)
	assert.NotNil(t, err)

	options := xslt.StylesheetOptions{IndentOutput: true}
	_, err = runHtmlConvertWithOptions("test", doc, options)
	assert.NotNil(t, err)

}

func TestGeneratePDF_KeepsEachResult(t *testing.T) {
	// The second document is smaller than the first one. If each result
	// shares one buffer, the second PDF writes over the start of the first.
	long := HtmlData("<html><body>" + strings.Repeat("<p>Moov 1120x PDF test page.</p>", 400) + "</body></html>")
	short := HtmlData("<html><body><p>short</p></body></html>")

	g := &htmlGenerator{}
	pdfs, err := g.GeneratePDF([]HtmlData{long, short})
	require.NoError(t, err)
	require.Len(t, pdfs, 2)

	for i, pdf := range pdfs {
		require.True(t, bytes.HasPrefix(pdf, []byte("%PDF")), "pdf %d", i)
		require.Equal(t, 1, bytes.Count(pdf, []byte("%%EOF")), "pdf %d", i)
	}
}
