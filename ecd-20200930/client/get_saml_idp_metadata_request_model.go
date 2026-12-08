// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSamlIdpMetadataRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDirectoryId(v string) *GetSamlIdpMetadataRequest
	GetDirectoryId() *string
	SetRegionId(v string) *GetSamlIdpMetadataRequest
	GetRegionId() *string
}

type GetSamlIdpMetadataRequest struct {
	// The ID of the office network for which you want to query the SAML IdP metadata.
	//
	// example:
	//
	// cn-hangzhou+dir-66xxxx
	DirectoryId *string `json:"DirectoryId,omitempty" xml:"DirectoryId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s GetSamlIdpMetadataRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSamlIdpMetadataRequest) GoString() string {
	return s.String()
}

func (s *GetSamlIdpMetadataRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *GetSamlIdpMetadataRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetSamlIdpMetadataRequest) SetDirectoryId(v string) *GetSamlIdpMetadataRequest {
	s.DirectoryId = &v
	return s
}

func (s *GetSamlIdpMetadataRequest) SetRegionId(v string) *GetSamlIdpMetadataRequest {
	s.RegionId = &v
	return s
}

func (s *GetSamlIdpMetadataRequest) Validate() error {
	return dara.Validate(s)
}
