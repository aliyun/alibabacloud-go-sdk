// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAccountConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeAccountConfigResponseBody
	GetCode() *string
	SetIsSupportClientSideEncryption(v bool) *DescribeAccountConfigResponseBody
	GetIsSupportClientSideEncryption() *bool
	SetIsSupportElasticGatewayBeta(v bool) *DescribeAccountConfigResponseBody
	GetIsSupportElasticGatewayBeta() *bool
	SetIsSupportGatewayLogging(v bool) *DescribeAccountConfigResponseBody
	GetIsSupportGatewayLogging() *bool
	SetIsSupportServerSideEncryption(v bool) *DescribeAccountConfigResponseBody
	GetIsSupportServerSideEncryption() *bool
	SetMessage(v string) *DescribeAccountConfigResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeAccountConfigResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeAccountConfigResponseBody
	GetSuccess() *bool
}

type DescribeAccountConfigResponseBody struct {
	// The status code. A value of 200 indicates success, and other status codes indicate errors.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// **[Deprecated]**.
	//
	// example:
	//
	// true
	IsSupportClientSideEncryption *bool `json:"IsSupportClientSideEncryption,omitempty" xml:"IsSupportClientSideEncryption,omitempty"`
	// **[Deprecated]**.
	IsSupportElasticGatewayBeta *bool `json:"IsSupportElasticGatewayBeta,omitempty" xml:"IsSupportElasticGatewayBeta,omitempty"`
	// Indicates whether the account supports gateway log monitoring. Valid values:
	//
	// - true: Supported.
	//
	// - false: Not supported.
	//
	// example:
	//
	// true
	IsSupportGatewayLogging *bool `json:"IsSupportGatewayLogging,omitempty" xml:"IsSupportGatewayLogging,omitempty"`
	// **[Deprecated]**.
	//
	// example:
	//
	// false
	IsSupportServerSideEncryption *bool `json:"IsSupportServerSideEncryption,omitempty" xml:"IsSupportServerSideEncryption,omitempty"`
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
	// ADBBF2E5-3B01-54D3-B2CA-F09EBD48****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The request result. Valid values:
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

func (s DescribeAccountConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAccountConfigResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAccountConfigResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeAccountConfigResponseBody) GetIsSupportClientSideEncryption() *bool {
	return s.IsSupportClientSideEncryption
}

func (s *DescribeAccountConfigResponseBody) GetIsSupportElasticGatewayBeta() *bool {
	return s.IsSupportElasticGatewayBeta
}

func (s *DescribeAccountConfigResponseBody) GetIsSupportGatewayLogging() *bool {
	return s.IsSupportGatewayLogging
}

func (s *DescribeAccountConfigResponseBody) GetIsSupportServerSideEncryption() *bool {
	return s.IsSupportServerSideEncryption
}

func (s *DescribeAccountConfigResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeAccountConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAccountConfigResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeAccountConfigResponseBody) SetCode(v string) *DescribeAccountConfigResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeAccountConfigResponseBody) SetIsSupportClientSideEncryption(v bool) *DescribeAccountConfigResponseBody {
	s.IsSupportClientSideEncryption = &v
	return s
}

func (s *DescribeAccountConfigResponseBody) SetIsSupportElasticGatewayBeta(v bool) *DescribeAccountConfigResponseBody {
	s.IsSupportElasticGatewayBeta = &v
	return s
}

func (s *DescribeAccountConfigResponseBody) SetIsSupportGatewayLogging(v bool) *DescribeAccountConfigResponseBody {
	s.IsSupportGatewayLogging = &v
	return s
}

func (s *DescribeAccountConfigResponseBody) SetIsSupportServerSideEncryption(v bool) *DescribeAccountConfigResponseBody {
	s.IsSupportServerSideEncryption = &v
	return s
}

func (s *DescribeAccountConfigResponseBody) SetMessage(v string) *DescribeAccountConfigResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeAccountConfigResponseBody) SetRequestId(v string) *DescribeAccountConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAccountConfigResponseBody) SetSuccess(v bool) *DescribeAccountConfigResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeAccountConfigResponseBody) Validate() error {
	return dara.Validate(s)
}
