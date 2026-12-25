// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayTypesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeGatewayTypesResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeGatewayTypesResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewayTypesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewayTypesResponseBody
	GetSuccess() *bool
	SetTypes(v string) *DescribeGatewayTypesResponseBody
	GetTypes() *string
}

type DescribeGatewayTypesResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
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
	// 787ECFD0-5F30-44C0-BB8F-56A964F66D01
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The available types of the gateway. The gateway types are separated by commas. Possible values:
	//
	// - File: file gateway.
	//
	// - Iscsi: iSCSI gateway.
	//
	// example:
	//
	// File,Iscsi
	Types *string `json:"Types,omitempty" xml:"Types,omitempty"`
}

func (s DescribeGatewayTypesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayTypesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayTypesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayTypesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayTypesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayTypesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayTypesResponseBody) GetTypes() *string {
	return s.Types
}

func (s *DescribeGatewayTypesResponseBody) SetCode(v string) *DescribeGatewayTypesResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayTypesResponseBody) SetMessage(v string) *DescribeGatewayTypesResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayTypesResponseBody) SetRequestId(v string) *DescribeGatewayTypesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayTypesResponseBody) SetSuccess(v bool) *DescribeGatewayTypesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayTypesResponseBody) SetTypes(v string) *DescribeGatewayTypesResponseBody {
	s.Types = &v
	return s
}

func (s *DescribeGatewayTypesResponseBody) Validate() error {
	return dara.Validate(s)
}
