// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayFileStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeGatewayFileStatusResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeGatewayFileStatusResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewayFileStatusResponseBody
	GetRequestId() *string
	SetStatus(v string) *DescribeGatewayFileStatusResponseBody
	GetStatus() *string
	SetSuccess(v bool) *DescribeGatewayFileStatusResponseBody
	GetSuccess() *bool
}

type DescribeGatewayFileStatusResponseBody struct {
	// The status code. A status code of 200 indicates that the request was successful.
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
	// The ID of the request.
	//
	// example:
	//
	// 1EDBC004-6B1C-4511-ACF5-0B4875BA****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the file in the file share of the file gateway. The following values are returned:
	//
	// - Not found: The file path does not exist.
	//
	// - Clean: The file is synchronized.
	//
	// - Waiting to upload: The file is waiting to be uploaded.
	//
	// - Uploading: The file is being uploaded.
	//
	// - Waiting to download: The file is waiting to be downloaded.
	//
	// - Downloading: The file is being downloaded.
	//
	// - Unknown status: The file status is unknown. We recommend that you retry the request.
	//
	// example:
	//
	// Clean
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The result of the request. The following values are returned:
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

func (s DescribeGatewayFileStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayFileStatusResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayFileStatusResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayFileStatusResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayFileStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayFileStatusResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DescribeGatewayFileStatusResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayFileStatusResponseBody) SetCode(v string) *DescribeGatewayFileStatusResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayFileStatusResponseBody) SetMessage(v string) *DescribeGatewayFileStatusResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayFileStatusResponseBody) SetRequestId(v string) *DescribeGatewayFileStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayFileStatusResponseBody) SetStatus(v string) *DescribeGatewayFileStatusResponseBody {
	s.Status = &v
	return s
}

func (s *DescribeGatewayFileStatusResponseBody) SetSuccess(v bool) *DescribeGatewayFileStatusResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayFileStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
