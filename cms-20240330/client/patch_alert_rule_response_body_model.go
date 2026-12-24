// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPatchAlertRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v int32) *PatchAlertRuleResponseBody
	GetData() *int32
	SetRequestId(v string) *PatchAlertRuleResponseBody
	GetRequestId() *string
}

type PatchAlertRuleResponseBody struct {
	// The number of updated rules.
	//
	// example:
	//
	// 6
	Data *int32 `json:"data,omitempty" xml:"data,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 33F1C328-1FE4-57F1-AAFA-ED1385027CB3
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s PatchAlertRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PatchAlertRuleResponseBody) GoString() string {
	return s.String()
}

func (s *PatchAlertRuleResponseBody) GetData() *int32 {
	return s.Data
}

func (s *PatchAlertRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PatchAlertRuleResponseBody) SetData(v int32) *PatchAlertRuleResponseBody {
	s.Data = &v
	return s
}

func (s *PatchAlertRuleResponseBody) SetRequestId(v string) *PatchAlertRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *PatchAlertRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
