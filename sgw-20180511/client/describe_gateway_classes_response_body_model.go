// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayClassesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetClasses(v string) *DescribeGatewayClassesResponseBody
	GetClasses() *string
	SetCode(v string) *DescribeGatewayClassesResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeGatewayClassesResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewayClassesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewayClassesResponseBody
	GetSuccess() *bool
}

type DescribeGatewayClassesResponseBody struct {
	// The gateway editions. The gateway specifications are separated by commas (,). Valid values:
	//
	// 	- Basic: the Basic edition
	//
	// 	- Standard: the Standard edition
	//
	// 	- Enhanced: the Enhanced edition
	//
	// 	- Advanced: the Performance Optimized edition
	//
	// example:
	//
	// Basic,Standard,Enhanced,Advanced
	Classes *string `json:"Classes,omitempty" xml:"Classes,omitempty"`
	// The status code. The status code 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// EC3D33E5-0F6B-4D1B-9B35-59A71EB3FA50
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeGatewayClassesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayClassesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayClassesResponseBody) GetClasses() *string {
	return s.Classes
}

func (s *DescribeGatewayClassesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayClassesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayClassesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayClassesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayClassesResponseBody) SetClasses(v string) *DescribeGatewayClassesResponseBody {
	s.Classes = &v
	return s
}

func (s *DescribeGatewayClassesResponseBody) SetCode(v string) *DescribeGatewayClassesResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayClassesResponseBody) SetMessage(v string) *DescribeGatewayClassesResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayClassesResponseBody) SetRequestId(v string) *DescribeGatewayClassesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayClassesResponseBody) SetSuccess(v bool) *DescribeGatewayClassesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayClassesResponseBody) Validate() error {
	return dara.Validate(s)
}
