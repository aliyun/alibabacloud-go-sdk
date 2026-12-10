// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestModelProviderConnectionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProviderTemplateId(v string) *TestModelProviderConnectionRequest
	GetProviderTemplateId() *string
}

type TestModelProviderConnectionRequest struct {
	// The ID of the configuration selected by the current tenant in the provider list.
	//
	// This parameter is required.
	//
	// example:
	//
	// mpt-example
	ProviderTemplateId *string `json:"ProviderTemplateId,omitempty" xml:"ProviderTemplateId,omitempty"`
}

func (s TestModelProviderConnectionRequest) String() string {
	return dara.Prettify(s)
}

func (s TestModelProviderConnectionRequest) GoString() string {
	return s.String()
}

func (s *TestModelProviderConnectionRequest) GetProviderTemplateId() *string {
	return s.ProviderTemplateId
}

func (s *TestModelProviderConnectionRequest) SetProviderTemplateId(v string) *TestModelProviderConnectionRequest {
	s.ProviderTemplateId = &v
	return s
}

func (s *TestModelProviderConnectionRequest) Validate() error {
	return dara.Validate(s)
}
