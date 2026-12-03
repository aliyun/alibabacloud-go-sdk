// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCertificateStateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOrderId(v int64) *DescribeCertificateStateRequest
	GetOrderId() *int64
}

type DescribeCertificateStateRequest struct {
	// The ID of the certificate application order to query.
	//
	// > You can obtain this ID by calling the [ListUserCertificateOrder](https://help.aliyun.com/document_detail/455804.html) operation.
	//
	// You must first purchase a certificate resource plan in the console, create a certificate application by using CreateCertificateForPackageRequest, and then use ListUserCertificateOrder (OrderType=CPACK or BUY) to obtain the OrderId. Make sure to distinguish between OrderId and CertificateId.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123451222
	OrderId *int64 `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
}

func (s DescribeCertificateStateRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCertificateStateRequest) GoString() string {
	return s.String()
}

func (s *DescribeCertificateStateRequest) GetOrderId() *int64 {
	return s.OrderId
}

func (s *DescribeCertificateStateRequest) SetOrderId(v int64) *DescribeCertificateStateRequest {
	s.OrderId = &v
	return s
}

func (s *DescribeCertificateStateRequest) Validate() error {
	return dara.Validate(s)
}
