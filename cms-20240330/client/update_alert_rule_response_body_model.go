// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v int32) *UpdateAlertRuleResponseBody
	GetData() *int32
	SetRequestId(v string) *UpdateAlertRuleResponseBody
	GetRequestId() *string
}

type UpdateAlertRuleResponseBody struct {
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
	// 51B6A3E8-EA9E-5143-BE11-8E5F83474C95
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateAlertRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertRuleResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAlertRuleResponseBody) GetData() *int32 {
	return s.Data
}

func (s *UpdateAlertRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAlertRuleResponseBody) SetData(v int32) *UpdateAlertRuleResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateAlertRuleResponseBody) SetRequestId(v string) *UpdateAlertRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAlertRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
