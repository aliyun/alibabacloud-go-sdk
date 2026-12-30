// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryPayAsYouGoQuotaRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *QueryPayAsYouGoQuotaRuleResponseBody
	GetCode() *string
	SetData(v []*QueryPayAsYouGoQuotaRuleResponseBodyData) *QueryPayAsYouGoQuotaRuleResponseBody
	GetData() []*QueryPayAsYouGoQuotaRuleResponseBodyData
	SetHttpStatusCode(v int32) *QueryPayAsYouGoQuotaRuleResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *QueryPayAsYouGoQuotaRuleResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryPayAsYouGoQuotaRuleResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryPayAsYouGoQuotaRuleResponseBody
	GetSuccess() *bool
}

type QueryPayAsYouGoQuotaRuleResponseBody struct {
	// The status code.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The response data.
	Data []*QueryPayAsYouGoQuotaRuleResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// E4C14AE6-E987-5C2F-9230-9960AB48F4F2
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s QueryPayAsYouGoQuotaRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryPayAsYouGoQuotaRuleResponseBody) GoString() string {
	return s.String()
}

func (s *QueryPayAsYouGoQuotaRuleResponseBody) GetCode() *string {
	return s.Code
}

func (s *QueryPayAsYouGoQuotaRuleResponseBody) GetData() []*QueryPayAsYouGoQuotaRuleResponseBodyData {
	return s.Data
}

func (s *QueryPayAsYouGoQuotaRuleResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *QueryPayAsYouGoQuotaRuleResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryPayAsYouGoQuotaRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryPayAsYouGoQuotaRuleResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryPayAsYouGoQuotaRuleResponseBody) SetCode(v string) *QueryPayAsYouGoQuotaRuleResponseBody {
	s.Code = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponseBody) SetData(v []*QueryPayAsYouGoQuotaRuleResponseBodyData) *QueryPayAsYouGoQuotaRuleResponseBody {
	s.Data = v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponseBody) SetHttpStatusCode(v int32) *QueryPayAsYouGoQuotaRuleResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponseBody) SetMessage(v string) *QueryPayAsYouGoQuotaRuleResponseBody {
	s.Message = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponseBody) SetRequestId(v string) *QueryPayAsYouGoQuotaRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponseBody) SetSuccess(v bool) *QueryPayAsYouGoQuotaRuleResponseBody {
	s.Success = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QueryPayAsYouGoQuotaRuleResponseBodyData struct {
	// The budget object type.
	//
	// example:
	//
	// workSpaceId
	AccSubObjType *string `json:"accSubObjType,omitempty" xml:"accSubObjType,omitempty"`
	// The budget object.
	//
	// example:
	//
	// ws-123abc
	AccSubObjValue *string `json:"accSubObjValue,omitempty" xml:"accSubObjValue,omitempty"`
	// The status of the alert rule.
	//
	// example:
	//
	// active
	AlertStatus *string `json:"alertStatus,omitempty" xml:"alertStatus,omitempty"`
	// The budget alert threshold. The value is a percentage. For example, to trigger an alert when the usage reaches 80%, set this parameter to 80.
	//
	// example:
	//
	// 80
	AlertThresholdAmount *float64 `json:"alertThresholdAmount,omitempty" xml:"alertThresholdAmount,omitempty"`
	// The current cumulative amount.
	//
	// example:
	//
	// 600
	CurrentAmount *float64 `json:"currentAmount,omitempty" xml:"currentAmount,omitempty"`
	// Specifies whether to immediately stop the service when the budget limit is reached.
	//
	// example:
	//
	// active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The budget limit threshold. Unit: CNY or USD, depending on the currency of the account.
	//
	// example:
	//
	// 1000
	ThresholdAmount *float64 `json:"thresholdAmount,omitempty" xml:"thresholdAmount,omitempty"`
}

func (s QueryPayAsYouGoQuotaRuleResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryPayAsYouGoQuotaRuleResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) GetAccSubObjType() *string {
	return s.AccSubObjType
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) GetAccSubObjValue() *string {
	return s.AccSubObjValue
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) GetAlertStatus() *string {
	return s.AlertStatus
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) GetAlertThresholdAmount() *float64 {
	return s.AlertThresholdAmount
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) GetCurrentAmount() *float64 {
	return s.CurrentAmount
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) GetThresholdAmount() *float64 {
	return s.ThresholdAmount
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) SetAccSubObjType(v string) *QueryPayAsYouGoQuotaRuleResponseBodyData {
	s.AccSubObjType = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) SetAccSubObjValue(v string) *QueryPayAsYouGoQuotaRuleResponseBodyData {
	s.AccSubObjValue = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) SetAlertStatus(v string) *QueryPayAsYouGoQuotaRuleResponseBodyData {
	s.AlertStatus = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) SetAlertThresholdAmount(v float64) *QueryPayAsYouGoQuotaRuleResponseBodyData {
	s.AlertThresholdAmount = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) SetCurrentAmount(v float64) *QueryPayAsYouGoQuotaRuleResponseBodyData {
	s.CurrentAmount = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) SetStatus(v string) *QueryPayAsYouGoQuotaRuleResponseBodyData {
	s.Status = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) SetThresholdAmount(v float64) *QueryPayAsYouGoQuotaRuleResponseBodyData {
	s.ThresholdAmount = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponseBodyData) Validate() error {
	return dara.Validate(s)
}
