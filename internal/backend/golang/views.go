package golang

import (
	"fmt"
	"strings"
)

type serverSpecView struct {
	DefaultBaseURL string
	HasPathToken   bool
	SegmentPrefix  string
	Variables      []string
}

type securitySchemeView struct {
	Key           string
	Kind          string // "bearer", "basic", "apiKey"
	In            string // "header", "query", "cookie" (for apiKey)
	ParamName     string // header/query/cookie name (for apiKey)
	TransportName string
	FieldName     string
	UserField     string
	PassField     string
}

type envelopeView struct {
	ErrorPrefix      string
	OKField          string
	ResultField      string
	ErrorCodeField   string
	DescriptionField string
	ParametersField  string
	ParametersType   string
}

type webhookView struct {
	GoName       string
	OperationID  string
	Path         string
	PayloadType  string
	SecretHeader string
}

type enumConstView struct {
	ConstName string
	Literal   string
}

type enumView struct {
	Name   string
	Doc    string
	GoType string
	Consts []enumConstView
}

type schemaView struct {
	Struct *structView
	Enum   *enumView
	Union  *unionView
}

type structView struct {
	Name          string
	Doc           string
	Embeds        []string
	Fields        []fieldView
	HasFile       bool
	HasUploadBody string
	HoistBody     string
	BindBody      string
}

type fieldView struct {
	Name    string
	Type    string
	JSONTag string
}

type definedVariantView struct {
	TypeName       string
	UnderlyingType string
	PrefixCond     string
	HasFile        bool
	HasUploadBody  string
	HoistBody      string
	BindBody       string
}

type unionView struct {
	Name               string
	Doc                string
	VariantIface       string
	MarkerMethod       string
	DefinedTypes       []definedVariantView
	Variants           []variantTagView
	DiscriminatorProp  string
	DiscriminatorCases []discriminatorCase
	DefaultVariant     string
	ConstRule          *constUnionView
	OverlapCases       []overlapCase
	HasFile            bool
	FileVariants       []string
}

type constUnionView struct {
	JSONField      string
	ConstValue     int64
	MatchedVariant string
	OtherVariant   string
}

type variantTagView struct {
	TypeName string
	Tag      string
}

type inlineUnionView struct {
	Name               string
	AllRefs            bool
	VariantIface       string
	MarkerMethod       string
	DefinedTypes       []definedVariantView
	Variants           []variantTagView
	DiscriminatorProp  string
	DiscriminatorCases []discriminatorCase
	DefaultVariant     string
	OverlapCases       []overlapCase
	Branches           []inlineBranchView
	HasFile            bool
	FileVariants       []string
	HasDirectFile      bool
	DirectFileField    string
	StringField        string
	HasUploadBody      string
	HoistBody          string
	BindBody           string
}

type inlineBranchView struct {
	FieldName  string
	GoType     string
	PrefixCond string
}

type paramView struct {
	WireName     string
	GoName       string
	ScalarType   string
	ElemType     string
	GoType       string
	Required     bool
	IsSlice      bool
	IsBytes      bool
	IsDate       bool
	ExplodeFalse bool
	Delimiter    string
}

func (p paramView) scalarExpr(expr string) string {
	if p.ElemType != "" && p.ElemType != p.ScalarType && !p.IsDate && !p.IsBytes {
		return fmt.Sprintf("%s(%s)", p.ScalarType, expr)
	}
	return expr
}

func (p paramView) FormatValue(expr string) string {
	se := p.scalarExpr(expr)
	switch {
	case p.IsBytes:
		return fmt.Sprintf("base64.StdEncoding.EncodeToString(%s)", strings.TrimPrefix(se, "*"))
	case p.IsDate:
		return fmt.Sprintf("%s.Format(time.DateOnly)", strings.TrimPrefix(se, "*"))
	case p.ScalarType == "int64":
		return fmt.Sprintf("strconv.FormatInt(%s, 10)", se)
	case p.ScalarType == "float64":
		return fmt.Sprintf("strconv.FormatFloat(%s, 'f', -1, 64)", se)
	case p.ScalarType == "bool":
		return fmt.Sprintf("strconv.FormatBool(%s)", se)
	case p.ScalarType == "time.Time":
		return fmt.Sprintf("%s.Format(time.RFC3339Nano)", strings.TrimPrefix(se, "*"))
	default:
		return se
	}
}

func (p paramView) FormatPathValue(expr string) string {
	if p.ScalarType == "string" {
		return fmt.Sprintf("url.PathEscape(%s)", p.scalarExpr(expr))
	}
	if p.ScalarType == "time.Time" || p.IsBytes || p.IsDate {
		return fmt.Sprintf("url.PathEscape(%s)", p.FormatValue(expr))
	}
	return p.FormatValue(expr)
}

func (p paramView) WrapParsed(expr string) string {
	if p.ElemType != "" && p.ElemType != p.ScalarType && !p.IsDate && !p.IsBytes {
		return fmt.Sprintf("%s(%s)", p.ElemType, expr)
	}
	return expr
}

func (p paramView) ParseHelper() string {
	switch {
	case p.IsBytes:
		return "_apic.parseBase64"
	case p.IsDate:
		return "_apic.parseDate"
	case p.ScalarType == "int64":
		return "_apic.parseInt64"
	case p.ScalarType == "float64":
		return "_apic.parseFloat64"
	case p.ScalarType == "bool":
		return "_apic.parseBool"
	case p.ScalarType == "time.Time":
		return "_apic.parseTime"
	default:
		return ""
	}
}

type queryStringView struct {
	FieldName  string
	GoType     string
	Required   bool
	EncodeBody string
	DecodeBody string
}

type errorCaseView struct {
	StatusCode  int    // exact HTTP code (e.g. 400, 404, 422); 0 for range/default
	RangeClass  int    // 4 for 4XX, 5 for 5XX; 0 otherwise
	IsDefault   bool   // true for "default"
	GoType      string // e.g. "ValidationError", "ProblemDetails", "CreateUser422Error"
	ContentType string // "application/problem+json" or "application/json"
}

type errorDecoderView struct {
	FuncName     string
	ExactErrors  []errorCaseView
	RangeErrors  []errorCaseView
	DefaultError *errorCaseView
}

type serverRouteFlags struct {
	HasStdRoute              bool
	HasUploadRoute           bool
	HasEmptyStdRoute         bool
	HasServerJSONBody        bool
	HasServerQuery           bool
	HasServerPathStr         bool
	HasServerPathStrEnum     bool
	HasServerQueryReqStr     bool
	HasServerQueryReqStrEnum bool
	HasServerQueryOptStr     bool
	HasServerQueryOptStrEnum bool
	HasServerQueryReq        bool
	HasServerQueryOpt        bool
}

func inspectServerRoutes(methods []methodView) serverRouteFlags {
	var f serverRouteFlags
	for _, m := range methods {
		if m.StreamMode == "" && !m.ResponseBinary {
			if m.HasUpload {
				f.HasUploadRoute = true
			} else {
				f.HasStdRoute = true
				if m.ResponseEmpty && len(m.ResponseHeaders) == 0 {
					f.HasEmptyStdRoute = true
				}
			}
		}
		if m.HasBody && !m.TextBody && !m.FormBody && !m.HasUpload {
			f.HasServerJSONBody = true
		}
		if len(m.QueryParams) > 0 || m.QueryString != nil {
			f.HasServerQuery = true
		}
		for _, p := range m.PathParams {
			if p.ScalarType == "string" {
				if p.ElemType == "string" {
					f.HasServerPathStr = true
				} else {
					f.HasServerPathStrEnum = true
				}
			}
		}
		for _, p := range m.QueryParams {
			if p.IsSlice {
				continue
			}
			switch {
			case p.Required && p.ScalarType == "string" && p.ElemType == "string":
				f.HasServerQueryReqStr = true
			case p.Required && p.ScalarType == "string":
				f.HasServerQueryReqStrEnum = true
			case !p.Required && p.ScalarType == "string" && p.ElemType == "string":
				f.HasServerQueryOptStr = true
			case !p.Required && p.ScalarType == "string":
				f.HasServerQueryOptStrEnum = true
			case p.Required && !p.IsBytes && p.ElemType == p.ScalarType:
				f.HasServerQueryReq = true
			case !p.Required && !p.IsBytes && p.ElemType == p.ScalarType:
				f.HasServerQueryOpt = true
			}
		}
	}
	return f
}

type methodView struct {
	HTTPMethod             string
	Path                   string
	OperationID            string
	GoName                 string
	Doc                    string
	SuccessStatus          int
	HasBody                bool
	FormBody               bool
	EncodeFormBody         string
	DecodeFormBody         string
	TextBody               bool
	TextBodyField          string
	HasUpload              bool
	HasUploadBody          string
	WriteMultipartBody     string
	DecodeMultipartBody    string
	PathParams             []paramView
	QueryParams            []paramView
	HeaderParams           []paramView
	CookieParams           []paramView
	QueryString            *queryStringView
	RequestType            string
	RequestFields          []fieldView
	ResponseType           string
	ResponseGoType         string
	ResponseEmbedded       bool
	ResponseEmpty          bool
	ResponseBinary         bool
	BinaryContentType      string
	ResponseText           bool
	TextContentType        string
	ResponseHeaders        []paramView
	ExactErrors            []errorCaseView
	RangeErrors            []errorCaseView
	DefaultError           *errorCaseView
	ErrorDecoderFunc       string
	StreamMode             string // "", "sse", "ndjson", or "jsonseq"
	StreamContentType      string
	RequireAuth            bool
	SecuritySchemesLiteral string
}

func (m methodView) HasTypedErrors() bool {
	return len(m.ExactErrors) > 0 || len(m.RangeErrors) > 0 || m.DefaultError != nil
}

func (m methodView) HasRequestParams() bool {
	return len(m.PathParams) > 0 || len(m.QueryParams) > 0 || len(m.HeaderParams) > 0 || len(m.CookieParams) > 0 || m.QueryString != nil
}

func (m methodView) NeedsDirectQueryVar() bool {
	if m.QueryString != nil {
		return true
	}
	for _, p := range m.QueryParams {
		if p.IsSlice || p.IsBytes || (p.ScalarType != "string" && p.ElemType != p.ScalarType) {
			return true
		}
	}
	return false
}
