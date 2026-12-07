// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSamlIdpMetadataRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *DeleteSamlIdpMetadataRequest
	GetBusinessChannel() *string
	SetIdpId(v string) *DeleteSamlIdpMetadataRequest
	GetIdpId() *string
}

type DeleteSamlIdpMetadataRequest struct {
	// The business channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The ID of the SAML identity source whose metadata you want to delete.
	//
	// example:
	//
	// idp-hlyexfvwert9m8****
	IdpId *string `json:"IdpId,omitempty" xml:"IdpId,omitempty"`
}

func (s DeleteSamlIdpMetadataRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSamlIdpMetadataRequest) GoString() string {
	return s.String()
}

func (s *DeleteSamlIdpMetadataRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *DeleteSamlIdpMetadataRequest) GetIdpId() *string {
	return s.IdpId
}

func (s *DeleteSamlIdpMetadataRequest) SetBusinessChannel(v string) *DeleteSamlIdpMetadataRequest {
	s.BusinessChannel = &v
	return s
}

func (s *DeleteSamlIdpMetadataRequest) SetIdpId(v string) *DeleteSamlIdpMetadataRequest {
	s.IdpId = &v
	return s
}

func (s *DeleteSamlIdpMetadataRequest) Validate() error {
	return dara.Validate(s)
}
