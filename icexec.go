package icexec

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"go/ast"
	"go/token"
	"io"
	"iter"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

type RawToken struct{ token.Token }

func (t RawToken) String() string {
	return t.Token.String()
}

type CommentDto struct {
	Slash int    `json:"slash"`
	Text  string `json:"text"`
}

type CommentGroupDto struct {
	List []CommentDto `json:"list"`
}

type IdentDto struct {
	NamePos int    `json:"name_pos"`
	Name    string `json:"name"`
}

type PositionDto struct {
	Filename string `json:"filename"`
	Offset   int    `json:"offset"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
}

type RawPosition token.Position

func (r RawPosition) Dto() PositionDto {
	return PositionDto(r)
}

type BasicLitDto struct {
	ValuePos int    `json:"value_pos"`
	Kind     string `json:"kind"`
	Value    string `json:"value"`
}

type ImportSpecDto struct {
	Doc     CommentGroupDto `json:"doc"`
	Name    IdentDto        `json:"name"`
	Path    BasicLitDto     `json:"path"`
	Comment CommentGroupDto `json:"comment"`
}

type RawComment struct{ *ast.Comment }

func (c RawComment) Text() string {
	if nil == c.Comment {
		return ""
	}

	return c.Comment.Text
}

func (c RawComment) Slash() int {
	if nil == c.Comment {
		return 0
	}

	return int(c.Comment.Slash)
}

func (c RawComment) Dto() CommentDto {
	return CommentDto{
		Slash: c.Slash(),
		Text:  c.Text(),
	}
}

type RawCommentGroup struct{ *ast.CommentGroup }

func (g RawCommentGroup) Text() string {
	if g.CommentGroup == nil {
		return ""
	}
	return g.CommentGroup.Text()
}

func (g RawCommentGroup) List() []*ast.Comment {
	if nil == g.CommentGroup {
		return nil
	}
	return g.CommentGroup.List
}

type RawIdent struct{ *ast.Ident }

func (i RawIdent) Name() string {
	if i.Ident == nil {
		return ""
	}
	return i.Ident.Name
}

type RawBasicLit struct{ *ast.BasicLit }

func (b RawBasicLit) ValuePos() int {
	if b.BasicLit == nil {
		return 0
	}
	return int(b.BasicLit.ValuePos)
}

func (b RawBasicLit) Kind() string {
	if b.BasicLit == nil {
		return ""
	}
	return b.BasicLit.Kind.String()
}

func (b RawBasicLit) Value() string {
	if b.BasicLit == nil {
		return ""
	}
	return b.BasicLit.Value
}

type RawImportSpec struct{ *ast.ImportSpec }

func (i RawImportSpec) Doc() RawCommentGroup {
	if nil == i.ImportSpec {
		return RawCommentGroup{}
	}

	return RawCommentGroup{CommentGroup: i.ImportSpec.Doc}
}

func (i RawImportSpec) Name() RawIdent {
	if i.ImportSpec == nil {
		return RawIdent{}
	}
	return RawIdent{Ident: i.ImportSpec.Name}
}

func (i RawImportSpec) Path() RawBasicLit {
	if i.ImportSpec == nil {
		return RawBasicLit{}
	}
	return RawBasicLit{BasicLit: i.ImportSpec.Path}
}

func (i RawImportSpec) Comment() RawCommentGroup {
	if i.ImportSpec == nil {
		return RawCommentGroup{}
	}
	return RawCommentGroup{CommentGroup: i.ImportSpec.Comment}
}

func (i RawImportSpec) EndPos() int {
	if i.ImportSpec == nil {
		return 0
	}
	return int(i.ImportSpec.EndPos)
}

//nolint:gochecknoglobals
var ComGrpEmpty CommentGroupDto = CommentGroupDto{
	List: []CommentDto{},
}

func (g RawCommentGroup) Dto() CommentGroupDto {
	if g.CommentGroup == nil {
		return ComGrpEmpty
	}

	list := make([]CommentDto, 0, len(g.CommentGroup.List))
	for _, c := range g.CommentGroup.List {
		list = append(list, RawComment{c}.Dto())
	}
	return CommentGroupDto{List: list}
}

func (i RawIdent) Pos() int {
	return int(i.Ident.NamePos)
}

func (i RawIdent) Dto() IdentDto {
	if i.Ident == nil {
		return IdentDto{}
	}
	return IdentDto{
		NamePos: i.Pos(),
		Name:    i.Ident.Name,
	}
}

func (b RawBasicLit) Dto() BasicLitDto {
	if b.BasicLit == nil {
		return BasicLitDto{}
	}
	return BasicLitDto{
		ValuePos: int(b.BasicLit.ValuePos),
		Kind:     b.BasicLit.Kind.String(),
		Value:    strings.Trim(b.BasicLit.Value, `"`),
	}
}

func (i RawImportSpec) Dto() ImportSpecDto {
	if i.ImportSpec == nil {
		return ImportSpecDto{
			Doc:     ComGrpEmpty,
			Name:    IdentDto{},
			Path:    BasicLitDto{},
			Comment: ComGrpEmpty,
		}
	}

	return ImportSpecDto{
		Doc:     i.Doc().Dto(),
		Name:    i.Name().Dto(),
		Path:    i.Path().Dto(),
		Comment: i.Comment().Dto(),
	}
}

type RawFile struct{ *ast.File }

func (f RawFile) Imports() []*ast.ImportSpec {
	if nil == f.File {
		return nil
	}

	return f.File.Imports
}

type Iter[T any] iter.Seq[T]

func (i Iter[T]) Raw() iter.Seq[T] { return iter.Seq[T](i) }

func (i Iter[T]) Ok() iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for t := range i {
			if !yield(t, nil) {
				return
			}
		}
	}
}

func IterMap[T, U any](original Iter[T], mapper func(T) U) Iter[U] {
	return func(yield func(U) bool) {
		for item := range original {
			var mapd U = mapper(item)
			if !yield(mapd) {
				return
			}
		}
	}
}

type Iter2[T any, U any] iter.Seq2[T, U]

func (i Iter2[T, U]) Raw() iter.Seq2[T, U] {
	return iter.Seq2[T, U](i)
}

func (i Iter2[T, U]) Chain(other Iter2[T, U]) Iter2[T, U] {
	return func(yield func(T, U) bool) {
		for t, u := range i {
			if !yield(t, u) {
				return
			}
		}

		for t, u := range other {
			if !yield(t, u) {
				return
			}
		}
	}
}

func (i Iter2[T, U]) TakeWhile(checker func(T, U) bool) Iter2[T, U] {
	return func(yield func(T, U) bool) {
		for itemT, itemU := range i {
			var ok bool = checker(itemT, itemU)
			if !ok {
				return
			}

			if !yield(itemT, itemU) {
				return
			}
		}
	}
}

func IterMap2[T, U any](original Iter2[T, error], mapper func(T) (U, error)) Iter2[U, error] {
	return func(yield func(U, error) bool) {
		var empty U

		for item, err := range original {
			if nil != err {
				yield(empty, err)
				return
			}
			mapd, e := mapper(item)
			if !yield(mapd, e) {
				return
			}
		}
	}
}

type FileDto struct {
	Imports []ImportSpecDto `json:"imports"`
}

func (f RawFile) Dto() FileDto {
	return FileDto{
		Imports: slices.Collect(
			IterMap(
				Iter[*ast.ImportSpec](slices.Values(f.Imports())),
				func(original *ast.ImportSpec) ImportSpecDto {
					return RawImportSpec{original}.Dto()
				},
			).Raw(),
		),
	}
}

func (f FileDto) ToJSON(enc *json.Encoder) error {
	for _, imp := range f.Imports {
		e := enc.Encode(imp)
		if nil != e {
			return e
		}
	}
	return nil
}

type RawPass struct{ *analysis.Pass }

func (p RawPass) Files() []*ast.File {
	if nil == p.Pass {
		return nil
	}

	return p.Pass.Files
}

type PassDto struct {
	Files []FileDto
}

func (p RawPass) Dto() PassDto {
	return PassDto{
		Files: slices.Collect(
			IterMap(
				Iter[*ast.File](slices.Values(p.Files())),
				func(original *ast.File) FileDto {
					return RawFile{original}.Dto()
				},
			).Raw(),
		),
	}
}

func (p PassDto) ToJSON(enc *json.Encoder) error {
	for _, file := range p.Files {
		e := file.ToJSON(enc)
		if nil != e {
			return e
		}
	}
	return nil
}

type RequestWriter struct{ io.Writer }

func (w RequestWriter) Write(pass PassDto) error {
	var bwtr *bufio.Writer = bufio.NewWriter(w.Writer)
	var enc *json.Encoder = json.NewEncoder(bwtr)
	return errors.Join(
		pass.ToJSON(enc),
		bwtr.Flush(),
	)
}

type TextEditDto struct {
	Pos     int    `json:"pos"`
	End     int    `json:"end"`
	NewText string `json:"new_text"`
}

func (t TextEditDto) ToEdit() analysis.TextEdit {
	return analysis.TextEdit{
		Pos:     token.Pos(t.Pos),
		End:     token.Pos(t.End),
		NewText: []byte(t.NewText),
	}
}

type SuggestedFixDto struct {
	Message   string        `json:"message"`
	TextEdits []TextEditDto `json:"text_edits"`
}

func (s SuggestedFixDto) ToFix() analysis.SuggestedFix {
	TextEdits := slices.Collect(
		IterMap(
			Iter[TextEditDto](slices.Values(s.TextEdits)),
			func(original TextEditDto) analysis.TextEdit {
				return original.ToEdit()
			},
		).Raw(),
	)
	return analysis.SuggestedFix{
		Message:   s.Message,
		TextEdits: TextEdits,
	}
}

type RelatedInfoDto struct {
	Pos     int    `json:"pos"`
	End     int    `json:"end"`
	Message string `json:"message"`
}

func (r RelatedInfoDto) ToRelated() analysis.RelatedInformation {
	return analysis.RelatedInformation{
		Pos:     token.Pos(r.Pos),
		End:     token.Pos(r.End),
		Message: r.Message,
	}
}

type ReportDto struct {
	Pos            int               `json:"pos"`
	End            int               `json:"end"`
	Category       string            `json:"category"`
	Message        string            `json:"message"`
	URL            string            `json:"url"`
	SuggestedFixes []SuggestedFixDto `json:"suggested_fixes"`
	Related        []RelatedInfoDto  `json:"related"`
}

func (r ReportDto) ToDiagnostic() analysis.Diagnostic {
	SuggestedFixes := slices.Collect(
		IterMap(
			Iter[SuggestedFixDto](slices.Values(r.SuggestedFixes)),
			func(original SuggestedFixDto) analysis.SuggestedFix {
				return original.ToFix()
			},
		).Raw(),
	)

	Related := slices.Collect(
		IterMap(
			Iter[RelatedInfoDto](slices.Values(r.Related)),
			func(original RelatedInfoDto) analysis.RelatedInformation {
				return original.ToRelated()
			},
		).Raw(),
	)

	return analysis.Diagnostic{
		Pos:            token.Pos(r.Pos),
		End:            token.Pos(r.End),
		Category:       r.Category,
		Message:        r.Message,
		URL:            r.URL,
		SuggestedFixes: SuggestedFixes,
		Related:        Related,
	}
}

type Results struct{ Reports iter.Seq2[ReportDto, error] }

type ResultReader struct{ io.Reader }

func (r ResultReader) ToReports() Results {
	Reports := func(yield func(ReportDto, error) bool) {
		var brdr io.Reader = bufio.NewReader(r.Reader)
		var dec *json.Decoder = json.NewDecoder(brdr)
		var buf ReportDto
		for {
			e := dec.Decode(&buf)
			if !yield(buf, e) {
				return
			}
		}
	}
	return Results{Reports}
}

type RawReporter func(
	context.Context,
	*analysis.Pass,
) iter.Seq2[analysis.Diagnostic, error]

type RawFileReporter func(
	context.Context,
	[]*ast.File,
) iter.Seq2[analysis.Diagnostic, error]

func (f RawFileReporter) ToRawReporter() RawReporter {
	return func(
		ctx context.Context,
		pass *analysis.Pass,
	) iter.Seq2[analysis.Diagnostic, error] {
		var files []*ast.File = RawPass{pass}.Files()
		return f(ctx, files)
	}
}

type FileReporter func(
	context.Context,
	[]FileDto,
) iter.Seq2[ReportDto, error]

func (f FileReporter) ToRaw() RawFileReporter {
	return func(
		ctx context.Context,
		files []*ast.File,
	) iter.Seq2[analysis.Diagnostic, error] {
		var dtos []FileDto = slices.Collect(
			IterMap(
				Iter[*ast.File](slices.Values(files)),
				func(original *ast.File) FileDto {
					return RawFile{original}.Dto()
				},
			).Raw(),
		)
		var reports iter.Seq2[ReportDto, error] = f(ctx, dtos)
		return IterMap2(
			Iter2[ReportDto, error](reports),
			func(original ReportDto) (analysis.Diagnostic, error) {
				return original.ToDiagnostic(), nil
			},
		).Raw()
	}
}
