// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayBlockVolumesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DeleteGatewayBlockVolumesRequest
	GetGatewayId() *string
	SetIndexId(v string) *DeleteGatewayBlockVolumesRequest
	GetIndexId() *string
	SetIsSourceDeletion(v bool) *DeleteGatewayBlockVolumesRequest
	GetIsSourceDeletion() *bool
	SetSecurityToken(v string) *DeleteGatewayBlockVolumesRequest
	GetSecurityToken() *string
}

type DeleteGatewayBlockVolumesRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwb***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The index ID. You can call the DescribeGatewayBlockVolumes operation to obtain the index ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// NFSalex-gx***
	IndexId *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	// Specifies whether to delete the source data. Valid values:
	//
	// - true: Deletes the data in the OSS bucket on Alibaba Cloud when the block gateway volume is deleted. Proceed with caution.
	//
	// - false: Does not delete the data in the OSS bucket on Alibaba Cloud when the block gateway volume is deleted.
	//
	// Default value: false.
	//
	// example:
	//
	// true
	IsSourceDeletion *bool   `json:"IsSourceDeletion,omitempty" xml:"IsSourceDeletion,omitempty"`
	SecurityToken    *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DeleteGatewayBlockVolumesRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayBlockVolumesRequest) GoString() string {
	return s.String()
}

func (s *DeleteGatewayBlockVolumesRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DeleteGatewayBlockVolumesRequest) GetIndexId() *string {
	return s.IndexId
}

func (s *DeleteGatewayBlockVolumesRequest) GetIsSourceDeletion() *bool {
	return s.IsSourceDeletion
}

func (s *DeleteGatewayBlockVolumesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DeleteGatewayBlockVolumesRequest) SetGatewayId(v string) *DeleteGatewayBlockVolumesRequest {
	s.GatewayId = &v
	return s
}

func (s *DeleteGatewayBlockVolumesRequest) SetIndexId(v string) *DeleteGatewayBlockVolumesRequest {
	s.IndexId = &v
	return s
}

func (s *DeleteGatewayBlockVolumesRequest) SetIsSourceDeletion(v bool) *DeleteGatewayBlockVolumesRequest {
	s.IsSourceDeletion = &v
	return s
}

func (s *DeleteGatewayBlockVolumesRequest) SetSecurityToken(v string) *DeleteGatewayBlockVolumesRequest {
	s.SecurityToken = &v
	return s
}

func (s *DeleteGatewayBlockVolumesRequest) Validate() error {
	return dara.Validate(s)
}
