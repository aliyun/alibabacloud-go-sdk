// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteWuyingServerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProductType(v string) *DeleteWuyingServerRequest
	GetProductType() *string
	SetWuyingServerId(v string) *DeleteWuyingServerRequest
	GetWuyingServerId() *string
}

type DeleteWuyingServerRequest struct {
	// The product type of the workstation. If this parameter is omitted, it is treated as WuyingServer. For an AI model workstation, set this parameter to WuyingModelServer.
	//
	// example:
	//
	// WuyingModelServer
	ProductType *string `json:"ProductType,omitempty" xml:"ProductType,omitempty"`
	// The ID of the workstation.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-0bw2f11****dial
	WuyingServerId *string `json:"WuyingServerId,omitempty" xml:"WuyingServerId,omitempty"`
}

func (s DeleteWuyingServerRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteWuyingServerRequest) GoString() string {
	return s.String()
}

func (s *DeleteWuyingServerRequest) GetProductType() *string {
	return s.ProductType
}

func (s *DeleteWuyingServerRequest) GetWuyingServerId() *string {
	return s.WuyingServerId
}

func (s *DeleteWuyingServerRequest) SetProductType(v string) *DeleteWuyingServerRequest {
	s.ProductType = &v
	return s
}

func (s *DeleteWuyingServerRequest) SetWuyingServerId(v string) *DeleteWuyingServerRequest {
	s.WuyingServerId = &v
	return s
}

func (s *DeleteWuyingServerRequest) Validate() error {
	return dara.Validate(s)
}
