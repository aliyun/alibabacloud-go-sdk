// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayLoggingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeGatewayLoggingResponseBody
	GetCode() *string
	SetGatewayLoggingStatus(v string) *DescribeGatewayLoggingResponseBody
	GetGatewayLoggingStatus() *string
	SetMessage(v string) *DescribeGatewayLoggingResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewayLoggingResponseBody
	GetRequestId() *string
	SetSlsLogstore(v string) *DescribeGatewayLoggingResponseBody
	GetSlsLogstore() *string
	SetSlsProject(v string) *DescribeGatewayLoggingResponseBody
	GetSlsProject() *string
	SetSuccess(v bool) *DescribeGatewayLoggingResponseBody
	GetSuccess() *bool
}

type DescribeGatewayLoggingResponseBody struct {
	// The status code. The status code 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The logging status of the gateway. Valid values:
	//
	// 	- None: Logging is not configured for the gateway.
	//
	// 	- Enabled: Logging is enabled.
	//
	// 	- Disabled: Logging is disabled.
	//
	// example:
	//
	// Enabled
	GatewayLoggingStatus *string `json:"GatewayLoggingStatus,omitempty" xml:"GatewayLoggingStatus,omitempty"`
	// The returned message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 17D08346-BD08-4107-BFBC-01A6AAD5F5FB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The Logstore name.
	//
	// example:
	//
	// alex***
	SlsLogstore *string `json:"SlsLogstore,omitempty" xml:"SlsLogstore,omitempty"`
	// The project name.
	//
	// example:
	//
	// 123***
	SlsProject *string `json:"SlsProject,omitempty" xml:"SlsProject,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeGatewayLoggingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayLoggingResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayLoggingResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayLoggingResponseBody) GetGatewayLoggingStatus() *string {
	return s.GatewayLoggingStatus
}

func (s *DescribeGatewayLoggingResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayLoggingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayLoggingResponseBody) GetSlsLogstore() *string {
	return s.SlsLogstore
}

func (s *DescribeGatewayLoggingResponseBody) GetSlsProject() *string {
	return s.SlsProject
}

func (s *DescribeGatewayLoggingResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayLoggingResponseBody) SetCode(v string) *DescribeGatewayLoggingResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayLoggingResponseBody) SetGatewayLoggingStatus(v string) *DescribeGatewayLoggingResponseBody {
	s.GatewayLoggingStatus = &v
	return s
}

func (s *DescribeGatewayLoggingResponseBody) SetMessage(v string) *DescribeGatewayLoggingResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayLoggingResponseBody) SetRequestId(v string) *DescribeGatewayLoggingResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayLoggingResponseBody) SetSlsLogstore(v string) *DescribeGatewayLoggingResponseBody {
	s.SlsLogstore = &v
	return s
}

func (s *DescribeGatewayLoggingResponseBody) SetSlsProject(v string) *DescribeGatewayLoggingResponseBody {
	s.SlsProject = &v
	return s
}

func (s *DescribeGatewayLoggingResponseBody) SetSuccess(v bool) *DescribeGatewayLoggingResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayLoggingResponseBody) Validate() error {
	return dara.Validate(s)
}
