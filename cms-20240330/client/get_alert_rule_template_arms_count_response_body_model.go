// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAlertRuleTemplateArmsCountResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v int32) *GetAlertRuleTemplateArmsCountResponseBody
	GetData() *int32
	SetRequestId(v string) *GetAlertRuleTemplateArmsCountResponseBody
	GetRequestId() *string
}

type GetAlertRuleTemplateArmsCountResponseBody struct {
	// The total number of alert rule templates in the queried ARMS region for the current account. If no matching templates are found, `0` is returned.
	//
	// example:
	//
	// 0
	Data *int32 `json:"data,omitempty" xml:"data,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 8b6ae2c4-1f9d-4ab0-83d7-2ecb1ab5f762
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetAlertRuleTemplateArmsCountResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAlertRuleTemplateArmsCountResponseBody) GoString() string {
	return s.String()
}

func (s *GetAlertRuleTemplateArmsCountResponseBody) GetData() *int32 {
	return s.Data
}

func (s *GetAlertRuleTemplateArmsCountResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAlertRuleTemplateArmsCountResponseBody) SetData(v int32) *GetAlertRuleTemplateArmsCountResponseBody {
	s.Data = &v
	return s
}

func (s *GetAlertRuleTemplateArmsCountResponseBody) SetRequestId(v string) *GetAlertRuleTemplateArmsCountResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAlertRuleTemplateArmsCountResponseBody) Validate() error {
	return dara.Validate(s)
}
