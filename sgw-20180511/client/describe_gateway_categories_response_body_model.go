// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayCategoriesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCategories(v string) *DescribeGatewayCategoriesResponseBody
	GetCategories() *string
	SetCode(v string) *DescribeGatewayCategoriesResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeGatewayCategoriesResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewayCategoriesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewayCategoriesResponseBody
	GetSuccess() *bool
}

type DescribeGatewayCategoriesResponseBody struct {
	// The gateway category. The following values are returned:
	//
	// - Aliyun: Alibaba Cloud Cloud Storage Gateway.
	//
	// - Apsara: hybrid cloud array gateway.
	//
	// example:
	//
	// Aliyun,Apsara
	Categories *string `json:"Categories,omitempty" xml:"Categories,omitempty"`
	// The status code. A value of 200 indicates that the request was successful. Other values indicate that the request failed.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The message that is returned.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 4DA9D8E2-2C27-5FD8-83D7-F0AA00C1****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. The following values are returned:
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

func (s DescribeGatewayCategoriesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayCategoriesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayCategoriesResponseBody) GetCategories() *string {
	return s.Categories
}

func (s *DescribeGatewayCategoriesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayCategoriesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayCategoriesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayCategoriesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayCategoriesResponseBody) SetCategories(v string) *DescribeGatewayCategoriesResponseBody {
	s.Categories = &v
	return s
}

func (s *DescribeGatewayCategoriesResponseBody) SetCode(v string) *DescribeGatewayCategoriesResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayCategoriesResponseBody) SetMessage(v string) *DescribeGatewayCategoriesResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayCategoriesResponseBody) SetRequestId(v string) *DescribeGatewayCategoriesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayCategoriesResponseBody) SetSuccess(v bool) *DescribeGatewayCategoriesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayCategoriesResponseBody) Validate() error {
	return dara.Validate(s)
}
