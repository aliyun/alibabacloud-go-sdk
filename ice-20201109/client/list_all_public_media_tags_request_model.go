// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAllPublicMediaTagsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessType(v string) *ListAllPublicMediaTagsRequest
	GetBusinessType() *string
	SetEntityId(v string) *ListAllPublicMediaTagsRequest
	GetEntityId() *string
}

type ListAllPublicMediaTagsRequest struct {
	// The media asset business type.
	//
	// example:
	//
	// "sticker"
	BusinessType *string `json:"BusinessType,omitempty" xml:"BusinessType,omitempty"`
	// The entity ID, used to distinguish different types of public copyright media assets. Valid values:
	//
	// - Copyright_Music: public copyright music.
	//
	// example:
	//
	// Copyright_Music
	EntityId *string `json:"EntityId,omitempty" xml:"EntityId,omitempty"`
}

func (s ListAllPublicMediaTagsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAllPublicMediaTagsRequest) GoString() string {
	return s.String()
}

func (s *ListAllPublicMediaTagsRequest) GetBusinessType() *string {
	return s.BusinessType
}

func (s *ListAllPublicMediaTagsRequest) GetEntityId() *string {
	return s.EntityId
}

func (s *ListAllPublicMediaTagsRequest) SetBusinessType(v string) *ListAllPublicMediaTagsRequest {
	s.BusinessType = &v
	return s
}

func (s *ListAllPublicMediaTagsRequest) SetEntityId(v string) *ListAllPublicMediaTagsRequest {
	s.EntityId = &v
	return s
}

func (s *ListAllPublicMediaTagsRequest) Validate() error {
	return dara.Validate(s)
}
