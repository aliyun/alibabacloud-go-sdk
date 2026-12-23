// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCloudGtmAddressPoolLbStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcceptLanguage(v string) *UpdateCloudGtmAddressPoolLbStrategyRequest
	GetAcceptLanguage() *string
	SetAddressLbStrategy(v string) *UpdateCloudGtmAddressPoolLbStrategyRequest
	GetAddressLbStrategy() *string
	SetAddressPoolId(v string) *UpdateCloudGtmAddressPoolLbStrategyRequest
	GetAddressPoolId() *string
	SetClientToken(v string) *UpdateCloudGtmAddressPoolLbStrategyRequest
	GetClientToken() *string
	SetSequenceLbStrategyMode(v string) *UpdateCloudGtmAddressPoolLbStrategyRequest
	GetSequenceLbStrategyMode() *string
}

type UpdateCloudGtmAddressPoolLbStrategyRequest struct {
	// The language in which the response is returned. Valid values:
	//
	// - zh-CN: Chinese.
	//
	// - en-US: English. This is the default value.
	//
	// example:
	//
	// en-US
	AcceptLanguage *string `json:"AcceptLanguage,omitempty" xml:"AcceptLanguage,omitempty"`
	// The load balancing policy for addresses in the address pool. Valid values:
	//
	// - round_robin: Round-robin. Returns all addresses for DNS resolution requests from any source and rotates the order of all addresses each time.
	//
	// - sequence: Sequential. Returns the address with the smaller sequence number for DNS resolution requests from any source. The sequence number indicates the priority of the address. A smaller sequence number indicates a higher priority. If the address with the smaller sequence number is unavailable, the address with the next smaller sequence number is returned.
	//
	// - weight: Weighted. Allows you to set different weights for each address to return addresses based on the weight ratio for DNS resolution queries.
	//
	// - source_nearest: Nearest access. Uses the intelligent DNS resolution feature. Global Traffic Manager (GTM) returns different addresses based on the source of the DNS resolution request to achieve nearest access for users.
	//
	// example:
	//
	// sequence
	AddressLbStrategy *string `json:"AddressLbStrategy,omitempty" xml:"AddressLbStrategy,omitempty"`
	// The ID of the address pool.
	//
	// example:
	//
	// pool-89528023225442****
	AddressPoolId *string `json:"AddressPoolId,omitempty" xml:"AddressPoolId,omitempty"`
	// The client token that is used to ensure the idempotence of the request. The client generates the token and must ensure that it is unique across different requests. The token can be up to 64 ASCII characters in length.
	//
	// example:
	//
	// 1ae05db4-10e7-11ef-b126-00163e24****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The service mode for recovering preceding resources when the load balancing policy for addresses is set to sequence. Valid values:
	//
	// - preemptive: Preemptive mode. When a preceding resource recovers, the address with the smaller sequence number is preferentially used.
	//
	// - non_preemptive: Non-preemptive mode. When a preceding resource recovers, the current address is still used.
	//
	// example:
	//
	// preemptive
	SequenceLbStrategyMode *string `json:"SequenceLbStrategyMode,omitempty" xml:"SequenceLbStrategyMode,omitempty"`
}

func (s UpdateCloudGtmAddressPoolLbStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCloudGtmAddressPoolLbStrategyRequest) GoString() string {
	return s.String()
}

func (s *UpdateCloudGtmAddressPoolLbStrategyRequest) GetAcceptLanguage() *string {
	return s.AcceptLanguage
}

func (s *UpdateCloudGtmAddressPoolLbStrategyRequest) GetAddressLbStrategy() *string {
	return s.AddressLbStrategy
}

func (s *UpdateCloudGtmAddressPoolLbStrategyRequest) GetAddressPoolId() *string {
	return s.AddressPoolId
}

func (s *UpdateCloudGtmAddressPoolLbStrategyRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateCloudGtmAddressPoolLbStrategyRequest) GetSequenceLbStrategyMode() *string {
	return s.SequenceLbStrategyMode
}

func (s *UpdateCloudGtmAddressPoolLbStrategyRequest) SetAcceptLanguage(v string) *UpdateCloudGtmAddressPoolLbStrategyRequest {
	s.AcceptLanguage = &v
	return s
}

func (s *UpdateCloudGtmAddressPoolLbStrategyRequest) SetAddressLbStrategy(v string) *UpdateCloudGtmAddressPoolLbStrategyRequest {
	s.AddressLbStrategy = &v
	return s
}

func (s *UpdateCloudGtmAddressPoolLbStrategyRequest) SetAddressPoolId(v string) *UpdateCloudGtmAddressPoolLbStrategyRequest {
	s.AddressPoolId = &v
	return s
}

func (s *UpdateCloudGtmAddressPoolLbStrategyRequest) SetClientToken(v string) *UpdateCloudGtmAddressPoolLbStrategyRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateCloudGtmAddressPoolLbStrategyRequest) SetSequenceLbStrategyMode(v string) *UpdateCloudGtmAddressPoolLbStrategyRequest {
	s.SequenceLbStrategyMode = &v
	return s
}

func (s *UpdateCloudGtmAddressPoolLbStrategyRequest) Validate() error {
	return dara.Validate(s)
}
