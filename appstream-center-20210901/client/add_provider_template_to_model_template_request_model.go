// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddProviderTemplateToModelTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetModelTemplateId(v string) *AddProviderTemplateToModelTemplateRequest
	GetModelTemplateId() *string
	SetProviderTemplateId(v string) *AddProviderTemplateToModelTemplateRequest
	GetProviderTemplateId() *string
}

type AddProviderTemplateToModelTemplateRequest struct {
	// The ID of the target model group. If the configuration has already been added, repeated calls return a success response.
	//
	// This parameter is required.
	//
	// example:
	//
	// mt-example
	ModelTemplateId *string `json:"ModelTemplateId,omitempty" xml:"ModelTemplateId,omitempty"`
	// The ID of the third-party provider configuration selected by the current tenant, which is obtained from ListModelProviderTemplates.
	//
	// This parameter is required.
	//
	// example:
	//
	// mpt-example
	ProviderTemplateId *string `json:"ProviderTemplateId,omitempty" xml:"ProviderTemplateId,omitempty"`
}

func (s AddProviderTemplateToModelTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s AddProviderTemplateToModelTemplateRequest) GoString() string {
	return s.String()
}

func (s *AddProviderTemplateToModelTemplateRequest) GetModelTemplateId() *string {
	return s.ModelTemplateId
}

func (s *AddProviderTemplateToModelTemplateRequest) GetProviderTemplateId() *string {
	return s.ProviderTemplateId
}

func (s *AddProviderTemplateToModelTemplateRequest) SetModelTemplateId(v string) *AddProviderTemplateToModelTemplateRequest {
	s.ModelTemplateId = &v
	return s
}

func (s *AddProviderTemplateToModelTemplateRequest) SetProviderTemplateId(v string) *AddProviderTemplateToModelTemplateRequest {
	s.ProviderTemplateId = &v
	return s
}

func (s *AddProviderTemplateToModelTemplateRequest) Validate() error {
	return dara.Validate(s)
}
