// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCustomerBasicDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessRelationType(v int32) *GetCustomerBasicDetailRequest
	GetBusinessRelationType() *int32
	SetCustomerPk(v int64) *GetCustomerBasicDetailRequest
	GetCustomerPk() *int64
}

type GetCustomerBasicDetailRequest struct {
	// The account association type. Valid values: 1: Cloud association. 2: MaaS association.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	BusinessRelationType *int32 `json:"BusinessRelationType,omitempty" xml:"BusinessRelationType,omitempty"`
	// The account ID (customer UID). It must be a positive number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	CustomerPk *int64 `json:"CustomerPk,omitempty" xml:"CustomerPk,omitempty"`
}

func (s GetCustomerBasicDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerBasicDetailRequest) GoString() string {
	return s.String()
}

func (s *GetCustomerBasicDetailRequest) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *GetCustomerBasicDetailRequest) GetCustomerPk() *int64 {
	return s.CustomerPk
}

func (s *GetCustomerBasicDetailRequest) SetBusinessRelationType(v int32) *GetCustomerBasicDetailRequest {
	s.BusinessRelationType = &v
	return s
}

func (s *GetCustomerBasicDetailRequest) SetCustomerPk(v int64) *GetCustomerBasicDetailRequest {
	s.CustomerPk = &v
	return s
}

func (s *GetCustomerBasicDetailRequest) Validate() error {
	return dara.Validate(s)
}
