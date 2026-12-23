// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCloudGtmAddressPoolRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcceptLanguage(v string) *DeleteCloudGtmAddressPoolRequest
	GetAcceptLanguage() *string
	SetAddressPoolId(v string) *DeleteCloudGtmAddressPoolRequest
	GetAddressPoolId() *string
	SetClientToken(v string) *DeleteCloudGtmAddressPoolRequest
	GetClientToken() *string
}

type DeleteCloudGtmAddressPoolRequest struct {
	// The language of the response. Valid values:
	//
	// - zh-CN: Chinese.
	//
	// - en-US: English. This is the default value.
	//
	// example:
	//
	// en-US
	AcceptLanguage *string `json:"AcceptLanguage,omitempty" xml:"AcceptLanguage,omitempty"`
	// The ID of the IPAM pool.
	//
	// example:
	//
	// pool-89528023225442****
	AddressPoolId *string `json:"AddressPoolId,omitempty" xml:"AddressPoolId,omitempty"`
	// The client token that is used to ensure the idempotence of the request. The client generates the token and ensures that it is unique across different requests. The token can contain up to 64 ASCII characters.
	//
	// example:
	//
	// 1ae05db4-10e7-11ef-b126-00163e24****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
}

func (s DeleteCloudGtmAddressPoolRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteCloudGtmAddressPoolRequest) GoString() string {
	return s.String()
}

func (s *DeleteCloudGtmAddressPoolRequest) GetAcceptLanguage() *string {
	return s.AcceptLanguage
}

func (s *DeleteCloudGtmAddressPoolRequest) GetAddressPoolId() *string {
	return s.AddressPoolId
}

func (s *DeleteCloudGtmAddressPoolRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DeleteCloudGtmAddressPoolRequest) SetAcceptLanguage(v string) *DeleteCloudGtmAddressPoolRequest {
	s.AcceptLanguage = &v
	return s
}

func (s *DeleteCloudGtmAddressPoolRequest) SetAddressPoolId(v string) *DeleteCloudGtmAddressPoolRequest {
	s.AddressPoolId = &v
	return s
}

func (s *DeleteCloudGtmAddressPoolRequest) SetClientToken(v string) *DeleteCloudGtmAddressPoolRequest {
	s.ClientToken = &v
	return s
}

func (s *DeleteCloudGtmAddressPoolRequest) Validate() error {
	return dara.Validate(s)
}
