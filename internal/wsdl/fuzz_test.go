package wsdl_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gunawanwijaya/apic/internal/wsdl"
)

func FuzzConvertWSDL(f *testing.F) {
	f.Add([]byte(`<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/s"><xs:element name="Ping" type="xs:string"/></xs:schema>`))
	f.Add([]byte(`<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"><xs:import schemaLocation="missing.xsd"/><xs:element name="A" type="xs:integer"/></xs:schema>`))
	f.Add([]byte(`<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/" xmlns:soap="http://schemas.xmlsoap.org/wsdl/soap/"><wsdl:binding name="B" type="P"><soap:binding style="document"/></wsdl:binding></wsdl:definitions>`))

	res := func(_ context.Context, target string) ([]byte, error) {
		return nil, fmt.Errorf("missing %s", target)
	}
	f.Fuzz(func(_ *testing.T, data []byte) {
		_, _ = wsdl.ConvertToOpenAPI(data, wsdl.Options{Resolver: res})
		_, _ = wsdl.ConvertToOpenAPIWithReport(data, wsdl.Options{Resolver: res, Partial: true})
	})
}
