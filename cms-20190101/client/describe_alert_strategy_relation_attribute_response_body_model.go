// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAlertStrategyRelationAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeAlertStrategyRelationAttributeResponseBody
	GetCode() *string
	SetData(v *AlertStrategyRelation) *DescribeAlertStrategyRelationAttributeResponseBody
	GetData() *AlertStrategyRelation
	SetMessage(v string) *DescribeAlertStrategyRelationAttributeResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeAlertStrategyRelationAttributeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeAlertStrategyRelationAttributeResponseBody
	GetSuccess() *bool
}

type DescribeAlertStrategyRelationAttributeResponseBody struct {
	// The business result code. The string `200` is returned when the request is processed successfully. The success example for this field and the failure example with the business code `400` for `Message` correspond to two separate requests when you invoke the API. For success messages, refer to the response returned when you successfully invoke the API. The mixed example assembled by the supporting tool is provided only to demonstrate the values of each field.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The association record between the alert rule and the notification policy, which includes the alert rule name and the notification policy UUID.
	Data *AlertStrategyRelation `json:"Data,omitempty" xml:"Data,omitempty"`
	// The error message returned when the request fails. This field is usually omitted when the business processing succeeds. The field example applies to a parameter validation failure scenario where the HTTP status code is 200 and the business code is the string `400`. The business field snippet in this failure response is `{"Code":"400","Message":"invalid request paramter"}`.
	//
	// example:
	//
	// invalid request paramter
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 12A3B456-C789-4D01-A2EF-3A45BC6DE789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is processed successfully. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeAlertStrategyRelationAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAlertStrategyRelationAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAlertStrategyRelationAttributeResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeAlertStrategyRelationAttributeResponseBody) GetData() *AlertStrategyRelation {
	return s.Data
}

func (s *DescribeAlertStrategyRelationAttributeResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeAlertStrategyRelationAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAlertStrategyRelationAttributeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeAlertStrategyRelationAttributeResponseBody) SetCode(v string) *DescribeAlertStrategyRelationAttributeResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeAlertStrategyRelationAttributeResponseBody) SetData(v *AlertStrategyRelation) *DescribeAlertStrategyRelationAttributeResponseBody {
	s.Data = v
	return s
}

func (s *DescribeAlertStrategyRelationAttributeResponseBody) SetMessage(v string) *DescribeAlertStrategyRelationAttributeResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeAlertStrategyRelationAttributeResponseBody) SetRequestId(v string) *DescribeAlertStrategyRelationAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAlertStrategyRelationAttributeResponseBody) SetSuccess(v bool) *DescribeAlertStrategyRelationAttributeResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeAlertStrategyRelationAttributeResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}
