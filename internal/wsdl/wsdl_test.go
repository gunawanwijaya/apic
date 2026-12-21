package wsdl_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/wsdl"
)

func TestDetectFormatAndIsXML(t *testing.T) {
	if !wsdl.IsXML([]byte("  <?xml version='1.0'?><definitions/>")) {
		t.Fatal("expected IsXML true")
	}
	if wsdl.IsXML([]byte(`{"openapi":"3.2.1"}`)) {
		t.Fatal("expected IsXML false for JSON")
	}
	cases := []struct {
		raw  string
		want string
	}{
		{`<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/"/>`, "wsdl@1.1"},
		{`<description xmlns="http://www.w3.org/ns/wsdl"/>`, "wsdl@2.0"},
		{`<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"/>`, "xsd@1.0"},
		{`<root/>`, "xml"},
		{`not-xml`, "xml"},
	}
	for _, tc := range cases {
		if got := wsdl.DetectFormat([]byte(tc.raw)); got != tc.want {
			t.Fatalf("DetectFormat(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestConvertWSDL11FullConstructsAndImports(t *testing.T) {
	files := map[string]string{
		"common.xsd": `<?xml version="1.0" encoding="UTF-8"?>
<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"
           targetNamespace="http://example.test/common/service"
           xmlns:tns="http://example.test/common/service"
           elementFormDefault="qualified" attributeFormDefault="qualified">
  <xs:simpleType name="AmountCode">
    <xs:restriction base="xs:token">
      <xs:minLength value="3"/>
      <xs:maxLength value="3"/>
      <xs:pattern value="[A-Z]{3}"/>
      <xs:enumeration value="USD"/>
      <xs:enumeration value="IDR"/>
    </xs:restriction>
  </xs:simpleType>
  <xs:simpleType name="StateUnion">
    <xs:union>
      <xs:simpleType>
        <xs:restriction base="xs:string">
          <xs:enumeration value="CA"/>
        </xs:restriction>
      </xs:simpleType>
      <xs:simpleType>
        <xs:restriction base="xs:string">
          <xs:enumeration value="NY"/>
        </xs:restriction>
      </xs:simpleType>
    </xs:union>
  </xs:simpleType>
  <xs:simpleType name="TagList">
    <xs:list itemType="xs:string"/>
  </xs:simpleType>
  <xs:complexType name="Money">
    <xs:simpleContent>
      <xs:extension base="xs:decimal">
        <xs:attribute name="currency" type="tns:AmountCode" use="required"/>
        <xs:attribute name="scale" type="xs:unsignedInt" default="2"/>
      </xs:extension>
    </xs:simpleContent>
  </xs:complexType>
  <xs:complexType name="BaseReq">
    <xs:sequence>
      <xs:element name="requestId" type="xs:string"/>
    </xs:sequence>
  </xs:complexType>
  <xs:complexType name="Shared">
    <xs:all>
      <xs:element name="flag" type="xs:boolean" minOccurs="1"/>
      <xs:element name="note" type="xs:string" minOccurs="0" nillable="true"/>
    </xs:all>
  </xs:complexType>
</xs:schema>`,
		"service.xsd": `<?xml version="1.0" encoding="UTF-8"?>
<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"
           targetNamespace="http://example.test/cards/service"
           xmlns:tns="http://example.test/cards/service"
           xmlns:cmn="http://example.test/common/service"
           elementFormDefault="qualified">
  <xs:import namespace="http://example.test/common/service" schemaLocation="common.xsd"/>
  <xs:complexType name="Shared" mixed="true">
    <xs:sequence>
      <xs:element name="code" type="xs:positiveInteger" default="1"/>
    </xs:sequence>
  </xs:complexType>
  <xs:element name="CreateVCNRequest">
    <xs:annotation><xs:documentation>Creates a VCN</xs:documentation></xs:annotation>
    <xs:complexType>
      <xs:complexContent>
        <xs:extension base="cmn:BaseReq">
          <xs:sequence>
            <xs:element name="limit" type="cmn:Money"/>
            <xs:element name="tags" type="xs:string" minOccurs="0" maxOccurs="unbounded"/>
            <xs:element name="created" type="xs:dateTime" minOccurs="0"/>
            <xs:element name="expires" type="xs:date" minOccurs="0"/>
            <xs:element name="score" type="xs:double" minOccurs="0"/>
            <xs:element name="raw" type="xs:base64Binary" minOccurs="0"/>
            <xs:choice>
              <xs:element name="cardId" type="xs:long"/>
              <xs:element name="alias" type="xs:string"/>
            </xs:choice>
          </xs:sequence>
        </xs:extension>
      </xs:complexContent>
    </xs:complexType>
  </xs:element>
  <xs:element name="CreateVCNResponse">
    <xs:complexType>
      <xs:sequence>
        <xs:element name="ok" type="xs:boolean"/>
        <xs:element name="shared" type="tns:Shared" nillable="true"/>
      </xs:sequence>
    </xs:complexType>
  </xs:element>
  <xs:element name="AuthHeader" type="xs:string"/>
  <xs:element name="ServiceFault" type="xs:string"/>
</xs:schema>`,
	}

	rootWSDL := `<?xml version="1.0" encoding="UTF-8"?>
<wsdl:definitions name="CardsAPI"
                  xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/"
                  xmlns:xs="http://www.w3.org/2001/XMLSchema"
                  xmlns:soap="http://schemas.xmlsoap.org/wsdl/soap/"
                  xmlns:soap12="http://schemas.xmlsoap.org/wsdl/soap12/"
                  xmlns:tns="http://example.test/cards/service"
                  targetNamespace="http://example.test/cards/service">
  <wsdl:documentation>Cards SOAP API</wsdl:documentation>
  <wsdl:types>
    <xs:schema>
      <xs:import namespace="http://example.test/cards/service" schemaLocation="service.xsd"/>
    </xs:schema>
  </wsdl:types>
  <wsdl:message name="CreateVCNIn">
    <wsdl:part name="body" element="tns:CreateVCNRequest"/>
  </wsdl:message>
  <wsdl:message name="CreateVCNOut">
    <wsdl:part name="body" element="tns:CreateVCNResponse"/>
  </wsdl:message>
  <wsdl:message name="HeaderMsg">
    <wsdl:part name="auth" element="tns:AuthHeader"/>
  </wsdl:message>
  <wsdl:message name="FaultMsg">
    <wsdl:part name="fault" element="tns:ServiceFault"/>
  </wsdl:message>
  <wsdl:portType name="CardsPort">
    <wsdl:operation name="CreateVCN">
      <wsdl:documentation>Issue VCN</wsdl:documentation>
      <wsdl:input message="tns:CreateVCNIn"/>
      <wsdl:output message="tns:CreateVCNOut"/>
      <wsdl:fault name="ServiceFault" message="tns:FaultMsg"/>
    </wsdl:operation>
  </wsdl:portType>
  <wsdl:binding name="CardsSoap11" type="tns:CardsPort">
    <soap:binding style="document" transport="http://schemas.xmlsoap.org/soap/http"/>
    <wsdl:operation name="CreateVCN">
      <soap:operation soapAction="urn:CreateVCN"/>
      <wsdl:input>
        <soap:header message="tns:HeaderMsg" part="auth" use="literal"/>
        <soap:body use="literal"/>
      </wsdl:input>
      <wsdl:output>
        <soap:body use="literal"/>
      </wsdl:output>
      <wsdl:fault name="ServiceFault"/>
    </wsdl:operation>
  </wsdl:binding>
  <wsdl:binding name="CardsSoap12" type="tns:CardsPort">
    <soap12:binding style="document" transport="http://schemas.xmlsoap.org/soap/http"/>
    <wsdl:operation name="CreateVCN">
      <soap12:operation soapAction="urn:CreateVCN12"/>
      <wsdl:input><soap12:body use="literal"/></wsdl:input>
      <wsdl:output><soap12:body use="literal"/></wsdl:output>
    </wsdl:operation>
  </wsdl:binding>
  <wsdl:service name="CardsService">
    <wsdl:port name="Soap11" binding="tns:CardsSoap11">
      <soap:address location="https://api.example.test/soap"/>
    </wsdl:port>
    <wsdl:port name="Soap12" binding="tns:CardsSoap12">
      <soap12:address location="https://api.example.test/soap12"/>
    </wsdl:port>
  </wsdl:service>
</wsdl:definitions>`

	res := func(_ context.Context, target string) ([]byte, error) {
		body, ok := files[target]
		if !ok {
			return nil, fmt.Errorf("missing: %s", target)
		}
		return []byte(body), nil
	}

	raw, err := wsdl.ConvertToOpenAPI([]byte(rootWSDL), wsdl.Options{Resolver: res})
	if err != nil {
		t.Fatalf("ConvertToOpenAPI failed: %v", err)
	}

	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("invalid output JSON: %v", err)
	}
	if doc["openapi"] != "3.2.1" {
		t.Fatalf("expected 3.2.1, got %v", doc["openapi"])
	}
	paths := doc["paths"].(map[string]any)
	if paths["/CardsPort/CreateVCN"] == nil {
		t.Fatalf("missing /CardsPort/CreateVCN path: %v", paths)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	for _, want := range []string{"Money", "AmountCode", "StateUnion", "TagList", "CreateVCNRequest", "CreateVCNResponse", "common_Shared", "cards_Shared"} {
		if schemas[want] == nil {
			t.Fatalf("missing expected schema %q in %v", want, schemas)
		}
		su, _ := schemas["StateUnion"].(map[string]any)
		if _, ok := su["anyOf"]; !ok {
			t.Fatalf("expected StateUnion to emit inclusive anyOf, got %v", su)
		}
		if _, ok := su["oneOf"]; ok {
			t.Fatalf("expected StateUnion not to emit exclusive oneOf, got %v", su)
		}
	}
}

func TestStandaloneXSDAndErrorGuards(t *testing.T) {
	xsd := `<?xml version="1.0"?>
<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://example.test/v1/schema">
  <xs:simpleType name="Limit">
    <xs:restriction base="xs:integer">
      <xs:minInclusive value="1"/>
      <xs:maxInclusive value="100"/>
      <xs:totalDigits value="3"/>
      <xs:fractionDigits value="0"/>
    </xs:restriction>
  </xs:simpleType>
  <xs:element name="Ping" type="xs:string"/>
</xs:schema>`

	raw, err := wsdl.ConvertToOpenAPI([]byte(xsd), wsdl.Options{})
	if err != nil {
		t.Fatalf("standalone XSD failed: %v", err)
	}
	if !strings.Contains(string(raw), `"Limit"`) || !strings.Contains(string(raw), `"Ping"`) {
		t.Fatalf("unexpected XSD output: %s", string(raw))
	}

	// Fail-closed negative cases
	badCases := []struct {
		name    string
		xml     string
		wantErr string
	}{
		{"wsdl20", `<description xmlns="http://www.w3.org/ns/wsdl"/>`, "WSDL 2.0"},
		{"redefine", `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"><xs:redefine schemaLocation="a.xsd"/></xs:schema>`, "xs:redefine"},
		{"missing-resolver", `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"><xs:import schemaLocation="a.xsd"/></xs:schema>`, "requires a resolver"},
		{"rpc-style", `<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/" xmlns:soap="http://schemas.xmlsoap.org/wsdl/soap/"><wsdl:binding name="B" type="P"><soap:binding style="rpc"/></wsdl:binding></wsdl:definitions>`, "unsupported style"},
		{"encoded-use", `<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/" xmlns:soap="http://schemas.xmlsoap.org/wsdl/soap/"><wsdl:binding name="B" type="P"><soap:binding style="document"/><wsdl:operation name="Op"><wsdl:input><soap:body use="encoded"/></wsdl:input></wsdl:operation></wsdl:binding></wsdl:definitions>`, "unsupported encoding"},
		{"unknown-root", `<hello/>`, "unsupported XML root"},
		{"malformed", `<wsdl:definitions>`, "parse XML"},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := wsdl.ConvertToOpenAPI([]byte(tc.xml), wsdl.Options{}); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got err=%v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestWSDLImportIncludeAndFacetsCoverage(t *testing.T) {
	files := map[string]string{
		"https://specs.example.test/v1/port.wsdl": `<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/" xmlns:tns="http://ex.test/p" targetNamespace="http://ex.test/p">
  <wsdl:import namespace="http://ex.test/p" location="./types.xsd"/>
  <wsdl:message name="MultiPart">
    <wsdl:part name="a" type="xs:int" xmlns:xs="http://www.w3.org/2001/XMLSchema"/>
    <wsdl:part name="b" type="xs:float" xmlns:xs="http://www.w3.org/2001/XMLSchema"/>
  </wsdl:message>
  <wsdl:message name="Fault1"><wsdl:part name="f" type="xs:string" xmlns:xs="http://www.w3.org/2001/XMLSchema"/></wsdl:message>
  <wsdl:message name="Fault2"><wsdl:part name="f" type="xs:string" xmlns:xs="http://www.w3.org/2001/XMLSchema"/></wsdl:message>
  <wsdl:portType name="PT">
    <wsdl:operation name="Do">
      <wsdl:input message="tns:MultiPart"/>
      <wsdl:fault name="F1" message="tns:Fault1"/>
      <wsdl:fault name="F2" message="tns:Fault2"/>
    </wsdl:operation>
  </wsdl:portType>
</wsdl:definitions>`,
		"https://specs.example.test/v1/types.xsd": `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/p" xmlns:tns="http://ex.test/p">
  <xs:include schemaLocation="./inc.xsd"/>
  <xs:simpleType name="ExclNum">
    <xs:restriction base="xs:decimal">
      <xs:minExclusive value="0.5"/>
      <xs:maxExclusive value="9.5"/>
      <xs:enumeration value="1.5"/>
    </xs:restriction>
  </xs:simpleType>
  <xs:simpleType name="ExactCode">
    <xs:restriction base="xs:string">
      <xs:length value="4"/>
    </xs:restriction>
  </xs:simpleType>
  <xs:complexType name="AllPrims">
    <xs:sequence>
      <xs:element name="n1" type="xs:negativeInteger"/>
      <xs:element name="n2" type="xs:nonPositiveInteger"/>
      <xs:element name="t" type="xs:time"/>
      <xs:element name="u" type="xs:anyURI"/>
      <xs:element name="a" type="xs:anyType"/>
      <xs:element name="r" ref="tns:IncElem" maxOccurs="3"/>
    </xs:sequence>
    <xs:attribute name="inlineAttr">
      <xs:simpleType><xs:restriction base="xs:string"><xs:enumeration value="A"/></xs:restriction></xs:simpleType>
    </xs:attribute>
  </xs:complexType>
</xs:schema>`,
		"https://specs.example.test/v1/inc.xsd": `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
  <xs:element name="IncElem" type="xs:string"/>
</xs:schema>`,
	}
	root := `<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/" xmlns:soap="http://schemas.xmlsoap.org/wsdl/soap/" xmlns:tns="http://ex.test/p" targetNamespace="http://ex.test/p">
  <wsdl:import namespace="http://ex.test/p" location="./port.wsdl"/>
  <wsdl:binding name="B" type="tns:PT">
    <soap:binding transport="http://schemas.xmlsoap.org/soap/http"/>
    <wsdl:operation name="Do">
      <soap:operation soapAction="urn:Do"/>
      <wsdl:input><soap:body use="literal"/></wsdl:input>
    </wsdl:operation>
  </wsdl:binding>
</wsdl:definitions>`

	res := func(_ context.Context, target string) ([]byte, error) {
		body, ok := files[target]
		if !ok {
			return nil, fmt.Errorf("missing %s", target)
		}
		return []byte(body), nil
	}
	out, err := wsdl.ConvertToOpenAPI([]byte(root), wsdl.Options{
		BaseRef:  "https://specs.example.test/v1/root.wsdl",
		Resolver: res,
	})
	if err != nil {
		t.Fatalf("WSDL import/include failed: %v", err)
	}
	if !strings.Contains(string(out), `"exclusiveMinimum"`) || !strings.Contains(string(out), `"IncElem"`) {
		t.Fatalf("missing expected compiled facets/include in output:\n%s", string(out))
	}
}

func TestLoaderEdgeCasesAndDiamondDedup(t *testing.T) {
	// 1. Diamond import deduplication + non-URL BaseRef + omitted schemaLocation + absolute ref
	files := map[string]string{
		"v2/a.xsd": `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/a">
  <xs:import namespace="http://ex.test/c" schemaLocation="../v1/common.xsd"/>
  <xs:import namespace="http://ex.test/noop"/>
  <xs:element name="A" type="xs:string"/>
</xs:schema>`,
		"v2/b.xsd": `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/b">
  <xs:import namespace="http://ex.test/c" schemaLocation="../v1/common.xsd"/>
  <xs:import namespace="http://ex.test/abs" schemaLocation="/abs/extra.xsd"/>
  <xs:element name="B" type="xs:string"/>
</xs:schema>`,
		"v1/common.xsd": `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/c">
  <xs:element name="C" type="xs:string"/>
</xs:schema>`,
		"/abs/extra.xsd": `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/abs">
  <xs:element name="Extra" type="xs:string"/>
</xs:schema>`,
		"bad.xsd":       `<xs:schema>`,
		"redefine.xsd":  `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"><xs:redefine schemaLocation="x.xsd"/></xs:schema>`,
		"bad_wsdl.wsdl": `<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/"><wsdl:import location="missing.xsd"/></wsdl:definitions>`,
	}
	calls := make(map[string]int)
	res := func(_ context.Context, target string) ([]byte, error) {
		calls[target]++
		if target == "huge.xsd" {
			return make([]byte, (32<<20)+1), nil
		}
		body, ok := files[target]
		if !ok {
			return nil, fmt.Errorf("not found: %s", target)
		}
		return []byte(body), nil
	}

	diamondRoot := `<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/" xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/root">
  <wsdl:import namespace="http://ex.test/noop"/>
  <wsdl:types>
    <xs:schema>
      <xs:import namespace="http://ex.test/a" schemaLocation="a.xsd"/>
      <xs:import namespace="http://ex.test/b" schemaLocation="b.xsd"/>
    </xs:schema>
  </wsdl:types>
</wsdl:definitions>`

	out, err := wsdl.ConvertToOpenAPI([]byte(diamondRoot), wsdl.Options{
		BaseRef:  "v2/root.wsdl",
		Resolver: res,
	})
	if err != nil {
		t.Fatalf("diamond WSDL failed: %v", err)
	}
	if calls["v1/common.xsd"] != 1 {
		t.Fatalf("expected v1/common.xsd resolved once via diamond dedup, got %d", calls["v1/common.xsd"])
	}
	if !strings.Contains(string(out), `"Extra"`) || !strings.Contains(string(out), `"C"`) {
		t.Fatalf("missing diamond schemas in output:\n%s", string(out))
	}

	// 2. Loader error paths: bad URI, bad base URL, bad relative URL, missing/malformed/huge/redefine imports
	errCases := []struct {
		name    string
		xml     string
		opts    wsdl.Options
		wantErr string
	}{
		{
			name:    "invalid-import-uri",
			xml:     `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"><xs:import schemaLocation="http://[::1"/></xs:schema>`,
			opts:    wsdl.Options{Resolver: res},
			wantErr: "invalid import URI",
		},
		{
			name:    "invalid-base-url",
			xml:     `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"><xs:import schemaLocation="./a.xsd"/></xs:schema>`,
			opts:    wsdl.Options{BaseRef: "://bad", Resolver: res},
			wantErr: "invalid base URL",
		},
		{
			name:    "invalid-relative-url",
			xml:     `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"><xs:import schemaLocation="%zz"/></xs:schema>`,
			opts:    wsdl.Options{BaseRef: "https://ex.test/root.xsd", Resolver: res},
			wantErr: "invalid relative import",
		},
		{
			name:    "missing-import",
			xml:     `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"><xs:import schemaLocation="nope.xsd"/></xs:schema>`,
			opts:    wsdl.Options{Resolver: res},
			wantErr: "not found",
		},
		{
			name:    "oversized-import",
			xml:     `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"><xs:import schemaLocation="huge.xsd"/></xs:schema>`,
			opts:    wsdl.Options{Resolver: res},
			wantErr: "exceeds max size",
		},
		{
			name:    "malformed-import",
			xml:     `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"><xs:import schemaLocation="bad.xsd"/></xs:schema>`,
			opts:    wsdl.Options{Resolver: res},
			wantErr: "parse external import",
		},
		{
			name:    "wsdl-import-redefine-xsd",
			xml:     `<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/"><wsdl:import location="redefine.xsd"/></wsdl:definitions>`,
			opts:    wsdl.Options{Resolver: res},
			wantErr: "xs:redefine",
		},
		{
			name:    "wsdl-import-nested-missing",
			xml:     `<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/"><wsdl:import location="bad_wsdl.wsdl"/></wsdl:definitions>`,
			opts:    wsdl.Options{Resolver: res},
			wantErr: "not found",
		},
		{
			name:    "wsdl-import-missing-resolver",
			xml:     `<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/"><wsdl:import location="a.wsdl"/></wsdl:definitions>`,
			opts:    wsdl.Options{},
			wantErr: "requires a resolver",
		},
	}
	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := wsdl.ConvertToOpenAPI([]byte(tc.xml), tc.opts); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got err=%v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestWSDLStrictUnknownTypeAndPartialFailureGraph(t *testing.T) {
	// Strict mode must fail closed on unknown QName (no silent string fallback)
	dangling := `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/s" xmlns:tns="http://ex.test/s">
  <xs:element name="Bad" type="tns:DoesNotExist"/>
</xs:schema>`
	if _, err := wsdl.ConvertToOpenAPI([]byte(dangling), wsdl.Options{}); err == nil || !strings.Contains(err.Error(), "unresolved XML type") {
		t.Fatalf("expected strict unresolved type error, got %v", err)
	}

	// Partial mode with missing Common.xsd prunes blocked types/ops and retains healthy ones
	partialWSDL := `<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/"
  xmlns:xs="http://www.w3.org/2001/XMLSchema"
  xmlns:soap="http://schemas.xmlsoap.org/wsdl/soap/"
  xmlns:tns="http://ex.test/cards"
  xmlns:cmn="http://ex.test/common"
  targetNamespace="http://ex.test/cards">
  <wsdl:types>
    <xs:schema targetNamespace="http://ex.test/cards" xmlns:tns="http://ex.test/cards" xmlns:cmn="http://ex.test/common">
      <xs:import namespace="http://ex.test/common" schemaLocation="Common.xsd"/>
      <xs:complexType name="BrokenLeaf">
        <xs:sequence><xs:element name="m" type="cmn:Money"/></xs:sequence>
      </xs:complexType>
      <xs:element name="BrokenReq" type="tns:BrokenLeaf"/>
      <xs:element name="HealthyReq" type="xs:string"/>
      <xs:element name="HealthyRes" type="xs:boolean"/>
    </xs:schema>
  </wsdl:types>
  <wsdl:message name="BIn"><wsdl:part name="p" element="tns:BrokenReq"/></wsdl:message>
  <wsdl:message name="HIn"><wsdl:part name="p" element="tns:HealthyReq"/></wsdl:message>
  <wsdl:message name="HOut"><wsdl:part name="p" element="tns:HealthyRes"/></wsdl:message>
  <wsdl:portType name="PT">
    <wsdl:operation name="BrokenOp"><wsdl:input message="tns:BIn"/><wsdl:output message="tns:HOut"/></wsdl:operation>
    <wsdl:operation name="HealthyOp"><wsdl:input message="tns:HIn"/><wsdl:output message="tns:HOut"/></wsdl:operation>
  </wsdl:portType>
  <wsdl:binding name="B" type="tns:PT">
    <soap:binding style="document" transport="http://schemas.xmlsoap.org/soap/http"/>
    <wsdl:operation name="BrokenOp"><soap:operation soapAction=""/><wsdl:input><soap:body use="literal"/></wsdl:input><wsdl:output><soap:body use="literal"/></wsdl:output></wsdl:operation>
    <wsdl:operation name="HealthyOp"><soap:operation soapAction=""/><wsdl:input><soap:body use="literal"/></wsdl:input><wsdl:output><soap:body use="literal"/></wsdl:output></wsdl:operation>
  </wsdl:binding>
</wsdl:definitions>`

	res, err := wsdl.ConvertToOpenAPIWithReport([]byte(partialWSDL), wsdl.Options{Partial: true})
	if err != nil {
		t.Fatalf("partial WSDL failed: %v", err)
	}
	if res.Graph == nil || len(res.Graph.Missing) != 1 || res.Graph.Missing[0] != "Common.xsd" {
		t.Fatalf("unexpected partial graph: %+v", res.Graph)
	}

	var doc map[string]any
	if err := json.Unmarshal(res.Spec, &doc); err != nil {
		t.Fatal(err)
	}
	paths := doc["paths"].(map[string]any)
	if paths["/PT/HealthyOp"] == nil || paths["/PT/BrokenOp"] != nil {
		t.Fatalf("expected only HealthyOp to survive pruning, got paths=%v", paths)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	if schemas["HealthyReq"] == nil || schemas["BrokenLeaf"] != nil || schemas["BrokenReq"] != nil {
		t.Fatalf("expected BrokenLeaf/BrokenReq pruned and HealthyReq kept, got %v", schemas)
	}
}
