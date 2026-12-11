// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVpconnFromVbrRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDryRun(v bool) *CreateVpconnFromVbrRequest
	GetDryRun() *bool
	SetOrderMode(v string) *CreateVpconnFromVbrRequest
	GetOrderMode() *string
	SetRegionId(v string) *CreateVpconnFromVbrRequest
	GetRegionId() *string
	SetToken(v string) *CreateVpconnFromVbrRequest
	GetToken() *string
	SetVbrId(v string) *CreateVpconnFromVbrRequest
	GetVbrId() *string
}

type CreateVpconnFromVbrRequest struct {
	// Specifies whether to only perform a dry run for this request. Valid values:
	//
	// - **true**: performs a dry run without transforming the shared Express Connect circuits. The system checks whether required parameters are specified, the request format, and the instance status. If the request fails the dry run, an error is returned. If the request passes the dry run, the request ID is returned.
	//
	// - **false*	- (default): sends a Normal request. If the request passes the dry run, the shared Express Connect circuits are transformed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The payer for the shared Express Connect circuits. Valid values:
	//
	// - **PayByPhysicalConnectionOwner**: The owner of the Express Connect circuit associated with the shared Express Connect circuits pays the fees.
	//
	// - **PayByVirtualPhysicalConnectionOwner**: The owner of the shared Express Connect circuits pays the fees.
	//
	// example:
	//
	// PayByVirtualPhysicalConnectionOwner
	OrderMode *string `json:"OrderMode,omitempty" xml:"OrderMode,omitempty"`
	// The region ID of the shared Express Connect circuits.
	//
	// You can invoke the [DescribeRegions](https://help.aliyun.com/document_detail/36063.html) operation to query region IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// Make sure that the client token is unique across different requests. The token can be up to 64 ASCII characters in length.
	//
	// example:
	//
	// CBCE910E-D396-4944-8****
	Token *string `json:"Token,omitempty" xml:"Token,omitempty"`
	// The instance ID of the cross-account VBR instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// vbr-bp136flp1mf8mlq6r****
	VbrId *string `json:"VbrId,omitempty" xml:"VbrId,omitempty"`
}

func (s CreateVpconnFromVbrRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateVpconnFromVbrRequest) GoString() string {
	return s.String()
}

func (s *CreateVpconnFromVbrRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateVpconnFromVbrRequest) GetOrderMode() *string {
	return s.OrderMode
}

func (s *CreateVpconnFromVbrRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateVpconnFromVbrRequest) GetToken() *string {
	return s.Token
}

func (s *CreateVpconnFromVbrRequest) GetVbrId() *string {
	return s.VbrId
}

func (s *CreateVpconnFromVbrRequest) SetDryRun(v bool) *CreateVpconnFromVbrRequest {
	s.DryRun = &v
	return s
}

func (s *CreateVpconnFromVbrRequest) SetOrderMode(v string) *CreateVpconnFromVbrRequest {
	s.OrderMode = &v
	return s
}

func (s *CreateVpconnFromVbrRequest) SetRegionId(v string) *CreateVpconnFromVbrRequest {
	s.RegionId = &v
	return s
}

func (s *CreateVpconnFromVbrRequest) SetToken(v string) *CreateVpconnFromVbrRequest {
	s.Token = &v
	return s
}

func (s *CreateVpconnFromVbrRequest) SetVbrId(v string) *CreateVpconnFromVbrRequest {
	s.VbrId = &v
	return s
}

func (s *CreateVpconnFromVbrRequest) Validate() error {
	return dara.Validate(s)
}
