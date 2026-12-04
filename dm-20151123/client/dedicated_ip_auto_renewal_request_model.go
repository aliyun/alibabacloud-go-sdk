// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDedicatedIpAutoRenewalRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoRenewal(v string) *DedicatedIpAutoRenewalRequest
	GetAutoRenewal() *string
	SetBuyResourceIds(v string) *DedicatedIpAutoRenewalRequest
	GetBuyResourceIds() *string
}

type DedicatedIpAutoRenewalRequest struct {
	// Specifies whether to enable auto-renewal.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	AutoRenewal *string `json:"AutoRenewal,omitempty" xml:"AutoRenewal,omitempty"`
	// The purchased instance IDs. Separate multiple instance IDs with commas.
	//
	// This parameter is required.
	//
	// example:
	//
	// dmipsg15cdc5517xxxxxx696b25f47xxx86271,dmipsg15cdc5517xxxxxx696b25f47xxx86272
	BuyResourceIds *string `json:"BuyResourceIds,omitempty" xml:"BuyResourceIds,omitempty"`
}

func (s DedicatedIpAutoRenewalRequest) String() string {
	return dara.Prettify(s)
}

func (s DedicatedIpAutoRenewalRequest) GoString() string {
	return s.String()
}

func (s *DedicatedIpAutoRenewalRequest) GetAutoRenewal() *string {
	return s.AutoRenewal
}

func (s *DedicatedIpAutoRenewalRequest) GetBuyResourceIds() *string {
	return s.BuyResourceIds
}

func (s *DedicatedIpAutoRenewalRequest) SetAutoRenewal(v string) *DedicatedIpAutoRenewalRequest {
	s.AutoRenewal = &v
	return s
}

func (s *DedicatedIpAutoRenewalRequest) SetBuyResourceIds(v string) *DedicatedIpAutoRenewalRequest {
	s.BuyResourceIds = &v
	return s
}

func (s *DedicatedIpAutoRenewalRequest) Validate() error {
	return dara.Validate(s)
}
