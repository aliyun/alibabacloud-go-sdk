// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeJobPerformanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeJobPerformanceResponseBody
	GetCode() *string
	SetData(v map[string]interface{}) *DescribeJobPerformanceResponseBody
	GetData() map[string]interface{}
	SetDynamicCode(v string) *DescribeJobPerformanceResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *DescribeJobPerformanceResponseBody
	GetDynamicMessage() *string
	SetErrCode(v string) *DescribeJobPerformanceResponseBody
	GetErrCode() *string
	SetErrMessage(v string) *DescribeJobPerformanceResponseBody
	GetErrMessage() *string
	SetHttpStatusCode(v int32) *DescribeJobPerformanceResponseBody
	GetHttpStatusCode() *int32
	SetRequestId(v string) *DescribeJobPerformanceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeJobPerformanceResponseBody
	GetSuccess() *bool
}

type DescribeJobPerformanceResponseBody struct {
	// The error code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned information.
	//
	// example:
	//
	// {}
	Data map[string]interface{} `json:"Data,omitempty" xml:"Data,omitempty"`
	// The dynamic error code. This parameter will be deprecated soon.
	//
	// example:
	//
	// 403
	DynamicCode *string `json:"DynamicCode,omitempty" xml:"DynamicCode,omitempty"`
	// The dynamic error message. This message is used to replace **%s*	- in the error message returned in the ErrMessage parameter.
	//
	// example:
	//
	// n99m9jx822k****
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// The error code returned when an error occurs.
	//
	// example:
	//
	// 200
	ErrCode *string `json:"ErrCode,omitempty" xml:"ErrCode,omitempty"`
	// The error message returned when an error occurs.
	//
	// example:
	//
	// The request processing has failed due to some unknown error.
	ErrMessage *string `json:"ErrMessage,omitempty" xml:"ErrMessage,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 210ec2e116055198849072222d****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. Valid values:
	//
	// - true: The request was successful.
	//
	// - false: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeJobPerformanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeJobPerformanceResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeJobPerformanceResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeJobPerformanceResponseBody) GetData() map[string]interface{} {
	return s.Data
}

func (s *DescribeJobPerformanceResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *DescribeJobPerformanceResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *DescribeJobPerformanceResponseBody) GetErrCode() *string {
	return s.ErrCode
}

func (s *DescribeJobPerformanceResponseBody) GetErrMessage() *string {
	return s.ErrMessage
}

func (s *DescribeJobPerformanceResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DescribeJobPerformanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeJobPerformanceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeJobPerformanceResponseBody) SetCode(v string) *DescribeJobPerformanceResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeJobPerformanceResponseBody) SetData(v map[string]interface{}) *DescribeJobPerformanceResponseBody {
	s.Data = v
	return s
}

func (s *DescribeJobPerformanceResponseBody) SetDynamicCode(v string) *DescribeJobPerformanceResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *DescribeJobPerformanceResponseBody) SetDynamicMessage(v string) *DescribeJobPerformanceResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *DescribeJobPerformanceResponseBody) SetErrCode(v string) *DescribeJobPerformanceResponseBody {
	s.ErrCode = &v
	return s
}

func (s *DescribeJobPerformanceResponseBody) SetErrMessage(v string) *DescribeJobPerformanceResponseBody {
	s.ErrMessage = &v
	return s
}

func (s *DescribeJobPerformanceResponseBody) SetHttpStatusCode(v int32) *DescribeJobPerformanceResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DescribeJobPerformanceResponseBody) SetRequestId(v string) *DescribeJobPerformanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeJobPerformanceResponseBody) SetSuccess(v bool) *DescribeJobPerformanceResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeJobPerformanceResponseBody) Validate() error {
	return dara.Validate(s)
}
