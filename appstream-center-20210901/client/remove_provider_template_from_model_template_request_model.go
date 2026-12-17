// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveProviderTemplateFromModelTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetModelTemplateId(v string) *RemoveProviderTemplateFromModelTemplateRequest
	GetModelTemplateId() *string
	SetProviderTemplateId(v string) *RemoveProviderTemplateFromModelTemplateRequest
	GetProviderTemplateId() *string
}

type RemoveProviderTemplateFromModelTemplateRequest struct {
	// The ID of the target model group. If both resources are valid and already dissociated, repeated calls return a success response. The provider configuration and models are retained after the removal.
	//
	// This parameter is required.
	//
	// example:
	//
	// mt-example
	ModelTemplateId *string `json:"ModelTemplateId,omitempty" xml:"ModelTemplateId,omitempty"`
	// The ID of the third-party provider configuration selected by the current tenant. You can obtain this ID by calling the ListModelProviderTemplates operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// mpt-example
	ProviderTemplateId *string `json:"ProviderTemplateId,omitempty" xml:"ProviderTemplateId,omitempty"`
}

func (s RemoveProviderTemplateFromModelTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveProviderTemplateFromModelTemplateRequest) GoString() string {
	return s.String()
}

func (s *RemoveProviderTemplateFromModelTemplateRequest) GetModelTemplateId() *string {
	return s.ModelTemplateId
}

func (s *RemoveProviderTemplateFromModelTemplateRequest) GetProviderTemplateId() *string {
	return s.ProviderTemplateId
}

func (s *RemoveProviderTemplateFromModelTemplateRequest) SetModelTemplateId(v string) *RemoveProviderTemplateFromModelTemplateRequest {
	s.ModelTemplateId = &v
	return s
}

func (s *RemoveProviderTemplateFromModelTemplateRequest) SetProviderTemplateId(v string) *RemoveProviderTemplateFromModelTemplateRequest {
	s.ProviderTemplateId = &v
	return s
}

func (s *RemoveProviderTemplateFromModelTemplateRequest) Validate() error {
	return dara.Validate(s)
}
