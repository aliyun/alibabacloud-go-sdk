// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBuySecretNoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCity(v string) *BuySecretNoRequest
	GetCity() *string
	SetDisplayPool(v bool) *BuySecretNoRequest
	GetDisplayPool() *bool
	SetOwnerId(v int64) *BuySecretNoRequest
	GetOwnerId() *int64
	SetPoolKey(v string) *BuySecretNoRequest
	GetPoolKey() *string
	SetResourceOwnerAccount(v string) *BuySecretNoRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *BuySecretNoRequest
	GetResourceOwnerId() *int64
	SetSecretNo(v string) *BuySecretNoRequest
	GetSecretNo() *string
	SetSpecId(v int64) *BuySecretNoRequest
	GetSpecId() *int64
}

type BuySecretNoRequest struct {
	// The location of the phone number.
	//
	// > - Currently, only locations in the Chinese mainland are supported.
	//
	// > - 95 numbers are not region-specific. If you purchase a 95 number, set this parameter to **Nationwide**.
	//
	// This parameter is required.
	//
	// example:
	//
	// Hangzhou
	City *string `json:"City,omitempty" xml:"City,omitempty"`
	// Specifies whether to place the phone number in the display number pool.
	//
	// > This parameter takes effect only for customers who have enabled the number display feature.
	//
	// example:
	//
	// true
	DisplayPool *bool  `json:"DisplayPool,omitempty" xml:"DisplayPool,omitempty"`
	OwnerId     *int64 `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The key of the number pool. Logon to the [Phone Number Privacy Protection console](https://dypls.console.aliyun.com/dypls.htm#/account) and view the number pool key in the **Number Pool Management*	- section.
	//
	// This parameter is required.
	//
	// example:
	//
	// FC123456
	PoolKey              *string `json:"PoolKey,omitempty" xml:"PoolKey,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The prefix of the phone number. When you purchase a phone number, if you specify **SecretNo**, the system performs a fuzzy match on phone numbers based on the specified prefix.
	//
	// > You can specify a prefix of up to 18 digits.
	//
	// example:
	//
	// 130
	SecretNo *string `json:"SecretNo,omitempty" xml:"SecretNo,omitempty"`
	// The type of the phone number. Valid values:
	//
	// - **1**: virtual operator number, such as 170 or 171.
	//
	// - **2**: carrier number.
	//
	// - **3**: 95 number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	SpecId *int64 `json:"SpecId,omitempty" xml:"SpecId,omitempty"`
}

func (s BuySecretNoRequest) String() string {
	return dara.Prettify(s)
}

func (s BuySecretNoRequest) GoString() string {
	return s.String()
}

func (s *BuySecretNoRequest) GetCity() *string {
	return s.City
}

func (s *BuySecretNoRequest) GetDisplayPool() *bool {
	return s.DisplayPool
}

func (s *BuySecretNoRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *BuySecretNoRequest) GetPoolKey() *string {
	return s.PoolKey
}

func (s *BuySecretNoRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *BuySecretNoRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *BuySecretNoRequest) GetSecretNo() *string {
	return s.SecretNo
}

func (s *BuySecretNoRequest) GetSpecId() *int64 {
	return s.SpecId
}

func (s *BuySecretNoRequest) SetCity(v string) *BuySecretNoRequest {
	s.City = &v
	return s
}

func (s *BuySecretNoRequest) SetDisplayPool(v bool) *BuySecretNoRequest {
	s.DisplayPool = &v
	return s
}

func (s *BuySecretNoRequest) SetOwnerId(v int64) *BuySecretNoRequest {
	s.OwnerId = &v
	return s
}

func (s *BuySecretNoRequest) SetPoolKey(v string) *BuySecretNoRequest {
	s.PoolKey = &v
	return s
}

func (s *BuySecretNoRequest) SetResourceOwnerAccount(v string) *BuySecretNoRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *BuySecretNoRequest) SetResourceOwnerId(v int64) *BuySecretNoRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *BuySecretNoRequest) SetSecretNo(v string) *BuySecretNoRequest {
	s.SecretNo = &v
	return s
}

func (s *BuySecretNoRequest) SetSpecId(v int64) *BuySecretNoRequest {
	s.SpecId = &v
	return s
}

func (s *BuySecretNoRequest) Validate() error {
	return dara.Validate(s)
}
