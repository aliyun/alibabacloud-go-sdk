// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserCertificateOrderRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int64) *ListUserCertificateOrderRequest
	GetCurrentPage() *int64
	SetKeyword(v string) *ListUserCertificateOrderRequest
	GetKeyword() *string
	SetOrderType(v string) *ListUserCertificateOrderRequest
	GetOrderType() *string
	SetResourceGroupId(v string) *ListUserCertificateOrderRequest
	GetResourceGroupId() *string
	SetShowSize(v int64) *ListUserCertificateOrderRequest
	GetShowSize() *int64
	SetStatus(v string) *ListUserCertificateOrderRequest
	GetStatus() *string
}

type ListUserCertificateOrderRequest struct {
	// The current page number for pagination.
	//
	// example:
	//
	// 1
	CurrentPage *int64 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The keyword for fuzzy search, which matches domain names or corresponding resource IDs.
	//
	// example:
	//
	// cert-instanceId
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// The resource type. Default value: **CPACK**. Valid values:
	//
	// - **CPACK**: Virtual resource order. Only orders generated from quotas are returned.
	//
	// - **BUY**: Sales order. Only orders generated from sales are returned. You can ignore this type in most cases.
	//
	// - **UPLOAD**: Uploaded certificate. Only uploaded certificates are returned.
	//
	// - **CERT**: Certificate. Both issued and uploaded certificates are returned.
	//
	// example:
	//
	// CPACK
	OrderType *string `json:"OrderType,omitempty" xml:"OrderType,omitempty"`
	// The resource group ID. You can obtain the ID by calling the [ListResources](https://help.aliyun.com/document_detail/2716559.html) operation.
	//
	// example:
	//
	// rg-ae******4wia
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The number of entries to return on each page. Default value: 50.
	//
	// example:
	//
	// 10
	ShowSize *int64 `json:"ShowSize,omitempty" xml:"ShowSize,omitempty"`
	// The order status. Valid values:
	//
	// - **PAYED**: Pending application. This value is valid when OrderType is set to CPACK or BUY.
	//
	// - **CHECKING**: Under review. This value is valid when OrderType is set to CPACK or BUY.
	//
	// - **CHECKED_FAIL**: Review failed. This value is valid when OrderType is set to CPACK or BUY.
	//
	// - **ISSUED**: Issued.
	//
	// - **WILLEXPIRED**: Expiring soon.
	//
	// - **EXPIRED**: Expired.
	//
	// - **NOTACTIVATED**: Not activated. This value is valid when OrderType is set to CPACK or BUY.
	//
	// - **REVOKED**: Revoked. This value is valid when OrderType is set to CPACK or BUY.
	//
	// If OrderType is set to CERT or UPLOAD and Status is left empty, valid certificates, including issued and expiring certificates, are returned by default. If OrderType is set to CPACK or BUY and Status is left empty, all orders are returned by default.
	//
	// example:
	//
	// ISSUED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListUserCertificateOrderRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUserCertificateOrderRequest) GoString() string {
	return s.String()
}

func (s *ListUserCertificateOrderRequest) GetCurrentPage() *int64 {
	return s.CurrentPage
}

func (s *ListUserCertificateOrderRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListUserCertificateOrderRequest) GetOrderType() *string {
	return s.OrderType
}

func (s *ListUserCertificateOrderRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListUserCertificateOrderRequest) GetShowSize() *int64 {
	return s.ShowSize
}

func (s *ListUserCertificateOrderRequest) GetStatus() *string {
	return s.Status
}

func (s *ListUserCertificateOrderRequest) SetCurrentPage(v int64) *ListUserCertificateOrderRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListUserCertificateOrderRequest) SetKeyword(v string) *ListUserCertificateOrderRequest {
	s.Keyword = &v
	return s
}

func (s *ListUserCertificateOrderRequest) SetOrderType(v string) *ListUserCertificateOrderRequest {
	s.OrderType = &v
	return s
}

func (s *ListUserCertificateOrderRequest) SetResourceGroupId(v string) *ListUserCertificateOrderRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListUserCertificateOrderRequest) SetShowSize(v int64) *ListUserCertificateOrderRequest {
	s.ShowSize = &v
	return s
}

func (s *ListUserCertificateOrderRequest) SetStatus(v string) *ListUserCertificateOrderRequest {
	s.Status = &v
	return s
}

func (s *ListUserCertificateOrderRequest) Validate() error {
	return dara.Validate(s)
}
