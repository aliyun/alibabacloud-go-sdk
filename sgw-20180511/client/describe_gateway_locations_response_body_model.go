// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayLocationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeGatewayLocationsResponseBody
	GetCode() *string
	SetLocations(v string) *DescribeGatewayLocationsResponseBody
	GetLocations() *string
	SetMessage(v string) *DescribeGatewayLocationsResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewayLocationsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewayLocationsResponseBody
	GetSuccess() *bool
}

type DescribeGatewayLocationsResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The list of gateway locations.
	//
	// example:
	//
	// Cloud,On_Premise
	Locations *string `json:"Locations,omitempty" xml:"Locations,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// C85521C5-AB12-52E0-8541-76E582C1DA2C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: The request succeeded.
	//
	// - false: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeGatewayLocationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayLocationsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayLocationsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayLocationsResponseBody) GetLocations() *string {
	return s.Locations
}

func (s *DescribeGatewayLocationsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayLocationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayLocationsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayLocationsResponseBody) SetCode(v string) *DescribeGatewayLocationsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayLocationsResponseBody) SetLocations(v string) *DescribeGatewayLocationsResponseBody {
	s.Locations = &v
	return s
}

func (s *DescribeGatewayLocationsResponseBody) SetMessage(v string) *DescribeGatewayLocationsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayLocationsResponseBody) SetRequestId(v string) *DescribeGatewayLocationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayLocationsResponseBody) SetSuccess(v bool) *DescribeGatewayLocationsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayLocationsResponseBody) Validate() error {
	return dara.Validate(s)
}
