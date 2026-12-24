// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayDesc(v string) *CreateGatewayRequest
	GetGatewayDesc() *string
	SetGatewayName(v string) *CreateGatewayRequest
	GetGatewayName() *string
	SetRegionId(v string) *CreateGatewayRequest
	GetRegionId() *string
}

type CreateGatewayRequest struct {
	// The description of the gateway, such as its purpose.
	//
	// example:
	//
	// DG_Test
	GatewayDesc *string `json:"GatewayDesc,omitempty" xml:"GatewayDesc,omitempty"`
	// The name of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// DG
	GatewayName *string `json:"GatewayName,omitempty" xml:"GatewayName,omitempty"`
	// The region where the new gateway is located.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s CreateGatewayRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayRequest) GoString() string {
	return s.String()
}

func (s *CreateGatewayRequest) GetGatewayDesc() *string {
	return s.GatewayDesc
}

func (s *CreateGatewayRequest) GetGatewayName() *string {
	return s.GatewayName
}

func (s *CreateGatewayRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateGatewayRequest) SetGatewayDesc(v string) *CreateGatewayRequest {
	s.GatewayDesc = &v
	return s
}

func (s *CreateGatewayRequest) SetGatewayName(v string) *CreateGatewayRequest {
	s.GatewayName = &v
	return s
}

func (s *CreateGatewayRequest) SetRegionId(v string) *CreateGatewayRequest {
	s.RegionId = &v
	return s
}

func (s *CreateGatewayRequest) Validate() error {
	return dara.Validate(s)
}
