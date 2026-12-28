// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAlertStrategyRelationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteAlertStrategyRelationResponseBody
	GetCode() *string
	SetData(v string) *DeleteAlertStrategyRelationResponseBody
	GetData() *string
	SetMessage(v string) *DeleteAlertStrategyRelationResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteAlertStrategyRelationResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteAlertStrategyRelationResponseBody
	GetSuccess() *bool
}

type DeleteAlertStrategyRelationResponseBody struct {
	// The business return code. A value of `200` indicates success. Business logic failure may also occur under HTTP `200`. For example, when the region to which the account belongs does not match the requested region, the business code is the string `403`. The success example of this field and the failure example of `Message` correspond to two independent calls. For field examples concatenated by supporting tools, check them item by item. The success response is based on the return of the same successful call.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The name of the alert returned when the notification policy is successfully dissociated. The value is the same as the `AlertName` in the request.
	//
	// example:
	//
	// ecs-demo-cpu-001
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The error message returned when the business logic fails. This field is usually omitted when the business logic succeeds. The example for this field applies only to business logic failure scenarios under HTTP `200`. When `Code` is the string `403` and `Message` contains `does not belong to this region`, it indicates that the region to which the account belongs does not match the requested region.
	//
	// example:
	//
	// user 1234********5678 does not belong to this region 12***
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request. The field example shows a trace ID generated when the backend does not receive an upstream request ID.
	//
	// example:
	//
	// cms_1a234b56789c4d01a23456789abcdef0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the business logic succeeded. A value of `true` indicates success, and a value of `false` indicates failure.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteAlertStrategyRelationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAlertStrategyRelationResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteAlertStrategyRelationResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteAlertStrategyRelationResponseBody) GetData() *string {
	return s.Data
}

func (s *DeleteAlertStrategyRelationResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteAlertStrategyRelationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteAlertStrategyRelationResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteAlertStrategyRelationResponseBody) SetCode(v string) *DeleteAlertStrategyRelationResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteAlertStrategyRelationResponseBody) SetData(v string) *DeleteAlertStrategyRelationResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteAlertStrategyRelationResponseBody) SetMessage(v string) *DeleteAlertStrategyRelationResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteAlertStrategyRelationResponseBody) SetRequestId(v string) *DeleteAlertStrategyRelationResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteAlertStrategyRelationResponseBody) SetSuccess(v bool) *DeleteAlertStrategyRelationResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteAlertStrategyRelationResponseBody) Validate() error {
	return dara.Validate(s)
}
