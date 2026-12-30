package app

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"hash/crc32"
	"io"
	"strconv"
	"strings"
)

func bookSizeError() error {
	return NewAppError(ErrInvalidArgument, "book exceeds 8 MiB, select a shorter range")
}

func escaped(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func (p BookPlan) heading(i int) string {
	c := p.Chapters[i]
	if c.Title != "" {
		return c.Label + " · " + c.Title
	}
	return c.Label
}

func renderBook(ctx context.Context, p BookPlan, text []string, format, digest string) (BookFile, error) {
	var out bytes.Buffer
	if format == "txt" {
		out.WriteString(p.Title + "\n")
		for i, body := range text {
			if err := ctx.Err(); err != nil {
				return BookFile{}, err
			}
			out.WriteString("\n" + p.heading(i) + "\n\n" + body + "\n")
		}
		if out.Len() > MaxBookBytes {
			return BookFile{}, bookSizeError()
		}
		return BookFile{out.Bytes(), "text/plain; charset=utf-8", "book.txt"}, nil
	}
	z := zip.NewWriter(&out)
	const mime = "application/epub+zip"
	// EPUB requires the first local header to contain the stored mimetype
	// without compression, extras or a trailing data descriptor.
	w, err := z.CreateRaw(&zip.FileHeader{Name: "mimetype", Method: zip.Store, CRC32: crc32.ChecksumIEEE([]byte(mime)), CompressedSize64: uint64(len(mime)), UncompressedSize64: uint64(len(mime))})
	if err != nil {
		return BookFile{}, err
	}
	if _, err = io.WriteString(w, mime); err != nil {
		return BookFile{}, err
	}
	total := len(mime)
	add := func(name, body string) error {
		total += len(body)
		if total > MaxBookBytes {
			return bookSizeError()
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		file, err := z.Create(name)
		if err != nil {
			return err
		}
		_, err = io.WriteString(file, body)
		return err
	}
	const decl = `<?xml version="1.0" encoding="UTF-8"?>`
	if err = add("META-INF/container.xml", decl+`<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="EPUB/book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`); err != nil {
		return BookFile{}, err
	}
	var manifest, spine, toc strings.Builder
	lang, title := escaped(p.Language), escaped(p.Title)
	xhtml := decl + `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" xml:lang="` + lang + `"><head><title>`
	for i, body := range text {
		id := "c" + strconv.Itoa(i+1)
		name := id + ".xhtml"
		label := escaped(p.heading(i))
		manifest.WriteString(`<item id="` + id + `" href="` + name + `" media-type="application/xhtml+xml"/>`)
		spine.WriteString(`<itemref idref="` + id + `"/>`)
		toc.WriteString(`<li><a href="` + name + `">` + label + `</a></li>`)
		var content strings.Builder
		content.WriteString(xhtml + label + `</title></head><body><h1>` + label + `</h1><div style="white-space:pre-wrap">`)
		if err = xml.EscapeText(&content, []byte(body)); err != nil {
			return BookFile{}, err
		}
		content.WriteString("</div></body></html>")
		if err = add("EPUB/"+name, content.String()); err != nil {
			return BookFile{}, err
		}
	}
	if err = add("EPUB/nav.xhtml", xhtml+title+`</title></head><body><nav epub:type="toc"><h1>`+title+`</h1><ol>`+toc.String()+`</ol></nav></body></html>`); err != nil {
		return BookFile{}, err
	}
	opf := decl + `<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="book">
 <metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:identifier id="book">urn:sha256:` + digest + `</dc:identifier>
 <dc:title>` + title + `</dc:title><dc:language>` + lang + `</dc:language><meta property="dcterms:modified">` + p.Modified + `</meta></metadata>
 <manifest><item id="toc" href="nav.xhtml" properties="nav" media-type="application/xhtml+xml"/>` + manifest.String() + `</manifest>
 <spine>` + spine.String() + `</spine></package>`
	if err = add("EPUB/book.opf", opf); err != nil {
		return BookFile{}, err
	}
	if err = z.Close(); err != nil {
		return BookFile{}, err
	}
	if out.Len() > MaxBookBytes {
		return BookFile{}, bookSizeError()
	}
	return BookFile{out.Bytes(), mime, "book.epub"}, nil
}
