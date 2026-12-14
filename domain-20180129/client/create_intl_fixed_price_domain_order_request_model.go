// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateIntlFixedPriceDomainOrderRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoPay(v bool) *CreateIntlFixedPriceDomainOrderRequest
	GetAutoPay() *bool
	SetContactId(v int64) *CreateIntlFixedPriceDomainOrderRequest
	GetContactId() *int64
	SetDomain(v string) *CreateIntlFixedPriceDomainOrderRequest
	GetDomain() *string
	SetExpectedPrice(v int64) *CreateIntlFixedPriceDomainOrderRequest
	GetExpectedPrice() *int64
	SetProductType(v int32) *CreateIntlFixedPriceDomainOrderRequest
	GetProductType() *int32
}

type CreateIntlFixedPriceDomainOrderRequest struct {
	// Specifies whether to enable automatic payment. Valid values:
	//
	// - false: Manual payment. This is the default value.
	//
	// - true: Automatic payment.
	//
	// example:
	//
	// true
	AutoPay *bool `json:"AutoPay,omitempty" xml:"AutoPay,omitempty"`
	// The ID of the contact.
	//
	// example:
	//
	// 13350500
	ContactId *int64 `json:"ContactId,omitempty" xml:"ContactId,omitempty"`
	// The domain name.
	//
	// example:
	//
	// appp16.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The expected price.
	//
	// example:
	//
	// 58.00
	ExpectedPrice *int64 `json:"ExpectedPrice,omitempty" xml:"ExpectedPrice,omitempty"`
	// The product type.
	//
	// example:
	//
	// 5
	ProductType *int32 `json:"ProductType,omitempty" xml:"ProductType,omitempty"`
}

func (s CreateIntlFixedPriceDomainOrderRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateIntlFixedPriceDomainOrderRequest) GoString() string {
	return s.String()
}

func (s *CreateIntlFixedPriceDomainOrderRequest) GetAutoPay() *bool {
	return s.AutoPay
}

func (s *CreateIntlFixedPriceDomainOrderRequest) GetContactId() *int64 {
	return s.ContactId
}

func (s *CreateIntlFixedPriceDomainOrderRequest) GetDomain() *string {
	return s.Domain
}

func (s *CreateIntlFixedPriceDomainOrderRequest) GetExpectedPrice() *int64 {
	return s.ExpectedPrice
}

func (s *CreateIntlFixedPriceDomainOrderRequest) GetProductType() *int32 {
	return s.ProductType
}

func (s *CreateIntlFixedPriceDomainOrderRequest) SetAutoPay(v bool) *CreateIntlFixedPriceDomainOrderRequest {
	s.AutoPay = &v
	return s
}

func (s *CreateIntlFixedPriceDomainOrderRequest) SetContactId(v int64) *CreateIntlFixedPriceDomainOrderRequest {
	s.ContactId = &v
	return s
}

func (s *CreateIntlFixedPriceDomainOrderRequest) SetDomain(v string) *CreateIntlFixedPriceDomainOrderRequest {
	s.Domain = &v
	return s
}

func (s *CreateIntlFixedPriceDomainOrderRequest) SetExpectedPrice(v int64) *CreateIntlFixedPriceDomainOrderRequest {
	s.ExpectedPrice = &v
	return s
}

func (s *CreateIntlFixedPriceDomainOrderRequest) SetProductType(v int32) *CreateIntlFixedPriceDomainOrderRequest {
	s.ProductType = &v
	return s
}

func (s *CreateIntlFixedPriceDomainOrderRequest) Validate() error {
	return dara.Validate(s)
}
