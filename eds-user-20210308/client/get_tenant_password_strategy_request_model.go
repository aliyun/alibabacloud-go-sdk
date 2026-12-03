// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantPasswordStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *GetTenantPasswordStrategyRequest
	GetBusinessChannel() *string
}

type GetTenantPasswordStrategyRequest struct {
	// The business channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
}

func (s GetTenantPasswordStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTenantPasswordStrategyRequest) GoString() string {
	return s.String()
}

func (s *GetTenantPasswordStrategyRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *GetTenantPasswordStrategyRequest) SetBusinessChannel(v string) *GetTenantPasswordStrategyRequest {
	s.BusinessChannel = &v
	return s
}

func (s *GetTenantPasswordStrategyRequest) Validate() error {
	return dara.Validate(s)
}
