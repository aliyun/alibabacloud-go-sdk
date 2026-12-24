// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableAlertRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v int32) *DisableAlertRulesResponseBody
	GetData() *int32
	SetRequestId(v string) *DisableAlertRulesResponseBody
	GetRequestId() *string
}

type DisableAlertRulesResponseBody struct {
	// The number of updated rules.
	//
	// example:
	//
	// 3
	Data *int32 `json:"data,omitempty" xml:"data,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 7B29AEF3-95F0-571D-A1C6-E31D59BAD3A4
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DisableAlertRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableAlertRulesResponseBody) GoString() string {
	return s.String()
}

func (s *DisableAlertRulesResponseBody) GetData() *int32 {
	return s.Data
}

func (s *DisableAlertRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableAlertRulesResponseBody) SetData(v int32) *DisableAlertRulesResponseBody {
	s.Data = &v
	return s
}

func (s *DisableAlertRulesResponseBody) SetRequestId(v string) *DisableAlertRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableAlertRulesResponseBody) Validate() error {
	return dara.Validate(s)
}
