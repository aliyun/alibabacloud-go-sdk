// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCatalogRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIsShared(v bool) *CreateCatalogRequest
	GetIsShared() *bool
	SetName(v string) *CreateCatalogRequest
	GetName() *string
	SetOptions(v map[string]*string) *CreateCatalogRequest
	GetOptions() map[string]*string
	SetShareId(v string) *CreateCatalogRequest
	GetShareId() *string
	SetType(v string) *CreateCatalogRequest
	GetType() *string
}

type CreateCatalogRequest struct {
	// Specifies whether the data catalog is shared.
	//
	// example:
	//
	// false
	IsShared *bool `json:"isShared,omitempty" xml:"isShared,omitempty"`
	// The name.
	//
	// example:
	//
	// catalog_demo
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The configuration parameter struct.
	//
	// example:
	//
	// {"comment":"Example catalog"}
	Options map[string]*string `json:"options,omitempty" xml:"options,omitempty"`
	// The share ID.
	//
	// example:
	//
	// share-xxxx
	ShareId *string `json:"shareId,omitempty" xml:"shareId,omitempty"`
	// The type.
	//
	// example:
	//
	// PAIMON
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateCatalogRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCatalogRequest) GoString() string {
	return s.String()
}

func (s *CreateCatalogRequest) GetIsShared() *bool {
	return s.IsShared
}

func (s *CreateCatalogRequest) GetName() *string {
	return s.Name
}

func (s *CreateCatalogRequest) GetOptions() map[string]*string {
	return s.Options
}

func (s *CreateCatalogRequest) GetShareId() *string {
	return s.ShareId
}

func (s *CreateCatalogRequest) GetType() *string {
	return s.Type
}

func (s *CreateCatalogRequest) SetIsShared(v bool) *CreateCatalogRequest {
	s.IsShared = &v
	return s
}

func (s *CreateCatalogRequest) SetName(v string) *CreateCatalogRequest {
	s.Name = &v
	return s
}

func (s *CreateCatalogRequest) SetOptions(v map[string]*string) *CreateCatalogRequest {
	s.Options = v
	return s
}

func (s *CreateCatalogRequest) SetShareId(v string) *CreateCatalogRequest {
	s.ShareId = &v
	return s
}

func (s *CreateCatalogRequest) SetType(v string) *CreateCatalogRequest {
	s.Type = &v
	return s
}

func (s *CreateCatalogRequest) Validate() error {
	return dara.Validate(s)
}
