# 1120x

1120x is a Go library for IRS Modernized e-File (MeF) returns. The goal of this project is to support as many IRS 1120-family and related e-file forms as it can.

Today, IRS Form 990 is the only form that the Go code supports. The code can parse IRS Form 990 MeF return XML and can render those returns to HTML and PDF. `CreateReturn` accepts only `ReturnTypeCd` `990`. A different return type fails with `failed to create tax return`.

Development is limited right now, so contributions that add other forms are welcome. See [Adding a form](CONTRIBUTING.md#adding-a-form) in the contributing guide.

The repository also includes IRS stylesheets for other form families and tax years. See [Bundled stylesheets](#bundled-stylesheets). The parser does not read these files. The PDF API uses them only for IRS 990 returns. It loads `IRS<form>.xsl` from the directory for the `returnVersion` year. Only the 2019 directory has `IRS990.xsl`.

## Table of contents

- [Prerequisites](#prerequisites)
- [Quick start](#quick-start)
- [PDF generation](#pdf-generation)
- [Bundled stylesheets](#bundled-stylesheets)
- [SOAP transmission](#soap-transmission)
- [Generating Go types from XSD files](#generating-go-types-from-xsd-files)
- [Getting help](#getting-help)
- [Supported and tested platforms](#supported-and-tested-platforms)
- [Contributing](#contributing)
- [License](#license)

## Prerequisites

You need Go 1.26 or higher. See the [Go install instructions](https://go.dev/doc/install).

The library links to libxml2 and libxslt, and it calls `xsltproc` to turn XML into HTML (the default generator mode). PDF output also needs `wkhtmltopdf` on your `PATH`.

On Debian or Ubuntu, install the development packages:

```
sudo apt-get update
sudo apt-get install -y pkg-config libxml2-dev libxslt1-dev xsltproc
```

Install `wkhtmltopdf` and put it on your `PATH`. The Linux CI job on Ubuntu 24.04 installs the [wkhtmltox 0.12.6.1-3 jammy package](https://github.com/wkhtmltopdf/packaging/releases/download/0.12.6.1-3/wkhtmltox_0.12.6.1-3.jammy_amd64.deb) and the font packages `xfonts-75dpi` and `xfonts-base`.

On macOS, the CI job installs:

```
brew install pkg-config libxml2 libxslt icu4c
```

It then installs the [wkhtmltox 0.12.6-2 macOS package](https://github.com/wkhtmltopdf/packaging/releases/download/0.12.6-2/wkhtmltox-0.12.6-2.macos-cocoa.pkg) and adds `/usr/local/bin` to `PATH`.

Without these packages, `go build ./...` fails with `Package libxml-2.0 was not found in the pkg-config search path`. Without `wkhtmltopdf`, PDF tests fail with `wkhtmltopdf not found`.

## Quick start

The following program reads the sample 990 return, builds one HTML file and one PDF file for each form in the return, and writes the PDF files to the current directory. Run it from the root of a 1120x clone so that it can find `test/testdata/irs990_return.xml`. The generator loads stylesheets from the `data/mef/Stylesheets` directory in this module.

```go
package main

import (
	"fmt"
	"os"

	"github.com/moov-io/1120x/pkg/pdf_generator"
)

func main() {
	input, err := os.ReadFile("test/testdata/irs990_return.xml")
	if err != nil {
		panic(err)
	}

	ret, err := pdf_generator.CreateReturn(input)
	if err != nil {
		panic(err)
	}

	form, err := pdf_generator.CreateReturnForm(ret)
	if err != nil {
		panic(err)
	}

	generator, err := pdf_generator.GetHtmlGenerator(form, nil, pdf_generator.GeneratorApplicationMode)
	if err != nil {
		panic(err)
	}

	htmls, err := generator.GenerateHtml()
	if err != nil {
		panic(err)
	}

	pdfs, err := generator.GeneratePDF(htmls)
	if err != nil {
		panic(err)
	}

	for i, pdf := range pdfs {
		name := fmt.Sprintf("990-%d.pdf", i)
		if err := os.WriteFile(name, pdf, 0600); err != nil {
			panic(err)
		}
		fmt.Printf("wrote %s (%d bytes)\n", name, len(pdf))
	}
}
```

On the sample file, this flow creates 6 PDF files (Form 990 and Schedules A, B, D, M, and O). The sample uses `returnVersion="2019v1.0"`, so the generator applies the 2019 stylesheets.

## PDF generation

The IRS publishes XSLT stylesheets that transform return XML into HTML. This library then converts that HTML to PDF with [go-wkhtmltopdf](https://github.com/SebastiaanKlippert/go-wkhtmltopdf) (based on `wkhtmltopdf`).

```
XML -> HTML -> PDF
```

Use the Go API in [Quick start](#quick-start) as the supported path. `CreateReturnForm` wraps each form in the structure that the stylesheets expect:

```
/AppData/SubmissionHeaderAndDocument/ReturnHeader
/AppData/SubmissionHeaderAndDocument/SubmissionDocument
```

If you call `xsltproc` yourself, you must supply that wrapper. This command exits 0, but the HTML does not contain the return data:

```
xsltproc data/mef/Stylesheets/2019/IRS990.xsl test/testdata/irs990_return.xml
```

`GetHtmlGenerator` has two modes:

- `GeneratorApplicationMode` (the default) runs the `xsltproc` program. See the [libxslt project](https://gitlab.gnome.org/GNOME/libxslt) for that tool.
- `GeneratorPackageMode` uses the [ratago](https://github.com/jbowtie/ratago) Go package. Some stylesheet parameters are invalid in this mode.

The generated HTML can reference IRS assets at absolute paths such as `/mef/rrprd/sdi/versioned/...` for CSS, images, and JavaScript. Copies of some of these files are in `data/mef/rrprd/` (common images, and the 2018 and 2019 styles, scripts, and images). The HTML uses absolute paths, so the PDF output may omit those assets.

## Bundled stylesheets

The stylesheets are in `data/mef/Stylesheets/<year>/`. This table lists what is in the tree today. This is not a list of forms that the Go API can parse.

| Year | Bundled form stylesheets | Compiles on its own |
|------|--------------------------|---------------------|
| 2014–2016 | IRS 1120 and IRS 1120 Eliminations or Adjustments only | No. These years are missing `PopulateTemplate.xsl`, `CommonPathRef.xsl`, `AddHeader.xsl`, and `AddOnTable.xsl`. |
| 2017 | A small 1120 and 1040-schedule set, plus IRS 4136, 4562, and 7004 | No. The shared files above are missing, and some `*Style.xsl` files are missing. |
| 2018 | A broader 1040 and 1120 family set, plus other forms | No. The shared files above are missing, and many `*Style.xsl` files are missing. |
| 2019 | A large set (more than 300 form stylesheets), including IRS 990 and its schedules, the 1120 family (1120, 1120-S, 1120-F, 1120-POL, and others), 1040, 94x, 2290, 8849, and many other IRS forms | Partly. Form files such as `IRS990.xsl` have their shared includes. `MasterStyle.xsl` includes `IRS8990Style.xsl` and `IRS8993Style.xsl`, which are missing. The 990 sample and the Go renderer use this year when `returnVersion` starts with `2019`. |
| 2020 | IRS 720, 941 (and schedules), 94x PIN registration, 2290, 6197, 6627, 8833, 8849 (and schedules), 8974, and Payment2. There are no 990 or 1120 stylesheets for 2020. | Partly. The top-level form stylesheets have their shared includes. The copies in `TY2020 (Quarterly Forms)/` include `PopulateTemplate.xsl` and other shared files from that subdirectory, and those files are not there. The Go API does not parse these forms. |

There are no stylesheets in this repository for years after 2020.

Do not run `xsltproc` on the 2014–2018 form files and expect a successful compile. Those directories do not include the shared IRS files that the form stylesheets import.

## SOAP transmission

`pkg/irs_990` can parse a 990 return (`Return.Parse`). Its manifest structs can unmarshal from XML. `Irs990File.ZipData` writes a submission zip file. The library does not read zip files. `pkg/efile` can build a SOAP envelope and SOAP attachments for an IRS 990 IFA transmission file (`Irs990TransmissionFile.SOAPEnvelope` and `SOAPAttachment`). The header type is `IFATransmissionHeaderType`. There is no A2A header type.

The library reads and writes XML. Some structs have JSON tags, but the library does not parse JSON input and does not write SQL.

## Generating Go types from XSD files

The Go types in this repository come from IRS XSD files. One way to generate types is [xsdgen](https://pkg.go.dev/aqwari.net/xml/cmd/xsdgen). The tool does not handle every IRS schema feature, so the process is manual:

1. Create a merged XSD file. `xsdgen` does not support the `include` tag, so replace `include` with `import` in a merged file.
2. Remove repeated Go structures from the generated code.
3. When a field has an `omitempty` tag, change the field to a pointer and add a JSON `omitempty` tag.
4. Remove unnecessary XML namespaces.

## Getting help

| Channel | Info |
| ------- | ---- |
| [Moov documentation](https://docs.moov.io/) | General Moov documentation. |
| [X @moov](https://x.com/moov) | Updates about Moov projects. |
| [GitHub Issues](https://github.com/moov-io/1120x/issues) | If you can reproduce a problem, open an issue on this repository. |
| [moov-io Slack](https://slack.moov.io/) | Join the Slack workspace to discuss the project. |

## Supported and tested platforms

- Debian 13 (libxml2 2.9.14 and libxslt 1.1.35)
- Ubuntu 24.04 (CI)
- macOS (CI)

The Linux CI job uses `ubuntu-24.04` because gokogiri does not build with the libxml2 and gcc versions on newer Ubuntu images. Windows is not in the CI matrix.

## Contributing

Yes please! Please review our [Contributing guide](CONTRIBUTING.md) and [Code of Conduct](https://github.com/moov-io/ach/blob/master/CODE_OF_CONDUCT.md) to get started. See [open issues](https://github.com/moov-io/1120x/issues) for something to help with.

This project uses [Go Modules](https://go.dev/blog/using-go-modules) and Go 1.26 or higher. See the [Go install instructions](https://go.dev/doc/install) for help setting up Go. You can download the source code, and we offer [tagged and released versions](https://github.com/moov-io/1120x/releases/latest) as well. We highly recommend you use a tagged release for production.

### Test Coverage

Improving test coverage is a good candidate for new contributors while also allowing the project to move more quickly by reducing regressions issues that might not be caught before a release is pushed out to our users. One great way to improve coverage is by adding edge cases and different inputs to functions (or [contributing and running fuzzers](https://github.com/dvyukov/go-fuzz)).

## License

Apache License 2.0 See [LICENSE](LICENSE) for details.
