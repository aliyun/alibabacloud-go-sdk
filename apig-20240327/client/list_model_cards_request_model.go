// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListModelCardsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *ListModelCardsRequest
	GetGatewayId() *string
	SetProvider(v string) *ListModelCardsRequest
	GetProvider() *string
}

type ListModelCardsRequest struct {
	// The target gateway ID. Specifies the gateway for which to query model cards.
	//
	// example:
	//
	// gw-example01
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The model provider identifier, used to filter model cards by model provider.
	//
	// example:
	//
	// qwen
	Provider *string `json:"provider,omitempty" xml:"provider,omitempty"`
}

func (s ListModelCardsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListModelCardsRequest) GoString() string {
	return s.String()
}

func (s *ListModelCardsRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ListModelCardsRequest) GetProvider() *string {
	return s.Provider
}

func (s *ListModelCardsRequest) SetGatewayId(v string) *ListModelCardsRequest {
	s.GatewayId = &v
	return s
}

func (s *ListModelCardsRequest) SetProvider(v string) *ListModelCardsRequest {
	s.Provider = &v
	return s
}

func (s *ListModelCardsRequest) Validate() error {
	return dara.Validate(s)
}
