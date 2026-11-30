package golang

import "strings"

type clientParamFlags struct {
	HasQOptStr       bool
	HasQOpt          bool
	HasQAddStrs      bool
	HasQJoinStrs     bool
	HasQOptJSON      bool
	HasQSliceJSON    bool
	HasHOptStr       bool
	HasRespHdrOptStr bool
	HasRespHdrOpt    bool
	HasFmtInt64      bool
	HasFmtFloat64    bool
	HasFmtTime       bool
	HasFmtDate       bool
}

func inspectClientParams(methods []methodView) clientParamFlags {
	var f clientParamFlags
	scanBody := func(body string) {
		if body == "" {
			return
		}
		f.HasQOptStr = f.HasQOptStr || strings.Contains(body, "_qOptStr(")
		f.HasQOpt = f.HasQOpt || strings.Contains(body, "_qOpt(")
		f.HasQAddStrs = f.HasQAddStrs || strings.Contains(body, "_qAddStrs(")
		f.HasQOptJSON = f.HasQOptJSON || strings.Contains(body, "_qOptJSON(")
		f.HasQSliceJSON = f.HasQSliceJSON || strings.Contains(body, "_qSliceJSON(")
		f.HasFmtInt64 = f.HasFmtInt64 || strings.Contains(body, "_fmtInt64")
		f.HasFmtFloat64 = f.HasFmtFloat64 || strings.Contains(body, "_fmtFloat64")
		f.HasFmtTime = f.HasFmtTime || strings.Contains(body, "_fmtTime")
		f.HasFmtDate = f.HasFmtDate || strings.Contains(body, "_fmtDate")
	}
	for _, m := range methods {
		scanBody(m.EncodeFormBody)
		if m.QueryString != nil {
			scanBody(m.QueryString.EncodeBody)
		}
		for _, p := range m.QueryParams {
			if p.IsSlice {
				if p.ScalarType == "string" {
					if p.ExplodeFalse {
						f.HasQJoinStrs = true
					} else {
						f.HasQAddStrs = true
					}
				}
				continue
			}
			if p.Required {
				continue
			}
			if p.ScalarType == "string" {
				f.HasQOptStr = true
			} else if !p.IsBytes && p.ElemType == p.ScalarType {
				f.HasQOpt = true
				switch p.FormatFunc() {
				case "_fmtInt64":
					f.HasFmtInt64 = true
				case "_fmtFloat64":
					f.HasFmtFloat64 = true
				case "_fmtTime":
					f.HasFmtTime = true
				case "_fmtDate":
					f.HasFmtDate = true
				}
			}
		}
		for _, p := range m.HeaderParams {
			if !p.IsSlice && !p.Required && p.ScalarType == "string" {
				f.HasHOptStr = true
			}
		}
		for _, p := range m.ResponseHeaders {
			if p.IsSlice || p.Required {
				continue
			}
			if p.ScalarType == "string" {
				f.HasRespHdrOptStr = true
			} else if !p.IsBytes && p.ElemType == p.ScalarType {
				f.HasRespHdrOpt = true
			}
		}
	}
	return f
}

type serverRouteFlags struct {
	HasStdRoute              bool
	HasUploadRoute           bool
	HasEmptyStdRoute         bool
	HasServerJSONBody        bool
	HasServerQuery           bool
	HasServerPath            bool
	HasServerPathStr         bool
	HasServerPathStrEnum     bool
	HasServerQueryReqStr     bool
	HasServerQueryReqStrEnum bool
	HasServerQueryOptStr     bool
	HasServerQueryOptStrEnum bool
	HasServerQueryReqStrs    bool
	HasServerQueryOptStrs    bool
	HasServerQueryReq        bool
	HasServerQueryOpt        bool
	HasServerHdrReqStr       bool
	HasServerHdrOptStr       bool
	HasFormOptStr            bool
	HasFormOpt               bool
	HasFormJSONDec           bool
}

func inspectServerRoutes(methods []methodView) serverRouteFlags {
	var f serverRouteFlags
	scanDec := func(body string) {
		if body == "" {
			return
		}
		f.HasFormOptStr = f.HasFormOptStr || strings.Contains(body, "_formOptStr(")
		f.HasFormOpt = f.HasFormOpt || strings.Contains(body, "_formOpt(")
		f.HasFormJSONDec = f.HasFormJSONDec || strings.Contains(body, "_formJSON(")
	}
	for _, m := range methods {
		scanDec(m.DecodeFormBody)
		if m.QueryString != nil {
			scanDec(m.QueryString.DecodeBody)
		}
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
			} else if p.ElemType == p.ScalarType {
				f.HasServerPath = true
			}
		}
		for _, p := range m.QueryParams {
			if p.IsSlice {
				if !p.ExplodeFalse && p.ScalarType == "string" {
					if p.Required {
						f.HasServerQueryReqStrs = true
					} else {
						f.HasServerQueryOptStrs = true
					}
				}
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
		for _, p := range m.HeaderParams {
			if !p.IsSlice && p.ScalarType == "string" {
				if p.Required {
					f.HasServerHdrReqStr = true
				} else {
					f.HasServerHdrOptStr = true
				}
			}
		}
	}
	return f
}
