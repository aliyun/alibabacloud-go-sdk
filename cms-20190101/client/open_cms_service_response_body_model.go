// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenCmsServiceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOrderId(v string) *OpenCmsServiceResponseBody
	GetOrderId() *string
	SetRequestId(v string) *OpenCmsServiceResponseBody
	GetRequestId() *string
}

type OpenCmsServiceResponseBody struct {
	// The order ID for the service activation.
	//
	// example:
	//
	// 211206750270***
	OrderId *string `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// E5A72B5B-4F44-438C-B68A-147FD5DC53A8
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s OpenCmsServiceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OpenCmsServiceResponseBody) GoString() string {
	return s.String()
}

func (s *OpenCmsServiceResponseBody) GetOrderId() *string {
	return s.OrderId
}

func (s *OpenCmsServiceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OpenCmsServiceResponseBody) SetOrderId(v string) *OpenCmsServiceResponseBody {
	s.OrderId = &v
	return s
}

func (s *OpenCmsServiceResponseBody) SetRequestId(v string) *OpenCmsServiceResponseBody {
	s.RequestId = &v
	return s
}

func (s *OpenCmsServiceResponseBody) Validate() error {
	return dara.Validate(s)
}
