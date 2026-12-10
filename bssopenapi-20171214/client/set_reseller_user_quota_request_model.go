// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetResellerUserQuotaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAmount(v string) *SetResellerUserQuotaRequest
	GetAmount() *string
	SetCurrency(v string) *SetResellerUserQuotaRequest
	GetCurrency() *string
	SetOutBizId(v string) *SetResellerUserQuotaRequest
	GetOutBizId() *string
	SetOwnerId(v int64) *SetResellerUserQuotaRequest
	GetOwnerId() *int64
}

type SetResellerUserQuotaRequest struct {
	// The amount. Unit: yuan.
	//
	// This parameter is required.
	//
	// example:
	//
	// 750
	Amount *string `json:"Amount,omitempty" xml:"Amount,omitempty"`
	// The currency type.
	//
	// example:
	//
	// CNY: Chinese yuan. USD: US dollar
	Currency *string `json:"Currency,omitempty" xml:"Currency,omitempty"`
	// The business ID.
	//
	// example:
	//
	// OD2022040818295234777795624764689
	OutBizId *string `json:"OutBizId,omitempty" xml:"OutBizId,omitempty"`
	// This parameter is required.
	OwnerId *int64 `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
}

func (s SetResellerUserQuotaRequest) String() string {
	return dara.Prettify(s)
}

func (s SetResellerUserQuotaRequest) GoString() string {
	return s.String()
}

func (s *SetResellerUserQuotaRequest) GetAmount() *string {
	return s.Amount
}

func (s *SetResellerUserQuotaRequest) GetCurrency() *string {
	return s.Currency
}

func (s *SetResellerUserQuotaRequest) GetOutBizId() *string {
	return s.OutBizId
}

func (s *SetResellerUserQuotaRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SetResellerUserQuotaRequest) SetAmount(v string) *SetResellerUserQuotaRequest {
	s.Amount = &v
	return s
}

func (s *SetResellerUserQuotaRequest) SetCurrency(v string) *SetResellerUserQuotaRequest {
	s.Currency = &v
	return s
}

func (s *SetResellerUserQuotaRequest) SetOutBizId(v string) *SetResellerUserQuotaRequest {
	s.OutBizId = &v
	return s
}

func (s *SetResellerUserQuotaRequest) SetOwnerId(v int64) *SetResellerUserQuotaRequest {
	s.OwnerId = &v
	return s
}

func (s *SetResellerUserQuotaRequest) Validate() error {
	return dara.Validate(s)
}
