// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyGatewayFileShareWatermarkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *ModifyGatewayFileShareWatermarkRequest
	GetGatewayId() *string
	SetIndexId(v string) *ModifyGatewayFileShareWatermarkRequest
	GetIndexId() *string
	SetSecurityToken(v string) *ModifyGatewayFileShareWatermarkRequest
	GetSecurityToken() *string
	SetWatermark(v int32) *ModifyGatewayFileShareWatermarkRequest
	GetWatermark() *int32
}

type ModifyGatewayFileShareWatermarkRequest struct {
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-0001xv7je3580031****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The ID of the file share. You can obtain the ID by calling the DescribeGatewayFileShares operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// NFSalex****
	IndexId       *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The watermark. The value must be within the following range:
	//
	// - Minimum value: 40.
	//
	// - Maximum value: 90.
	//
	// This parameter is required.
	//
	// example:
	//
	// 40
	Watermark *int32 `json:"Watermark,omitempty" xml:"Watermark,omitempty"`
}

func (s ModifyGatewayFileShareWatermarkRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyGatewayFileShareWatermarkRequest) GoString() string {
	return s.String()
}

func (s *ModifyGatewayFileShareWatermarkRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ModifyGatewayFileShareWatermarkRequest) GetIndexId() *string {
	return s.IndexId
}

func (s *ModifyGatewayFileShareWatermarkRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *ModifyGatewayFileShareWatermarkRequest) GetWatermark() *int32 {
	return s.Watermark
}

func (s *ModifyGatewayFileShareWatermarkRequest) SetGatewayId(v string) *ModifyGatewayFileShareWatermarkRequest {
	s.GatewayId = &v
	return s
}

func (s *ModifyGatewayFileShareWatermarkRequest) SetIndexId(v string) *ModifyGatewayFileShareWatermarkRequest {
	s.IndexId = &v
	return s
}

func (s *ModifyGatewayFileShareWatermarkRequest) SetSecurityToken(v string) *ModifyGatewayFileShareWatermarkRequest {
	s.SecurityToken = &v
	return s
}

func (s *ModifyGatewayFileShareWatermarkRequest) SetWatermark(v int32) *ModifyGatewayFileShareWatermarkRequest {
	s.Watermark = &v
	return s
}

func (s *ModifyGatewayFileShareWatermarkRequest) Validate() error {
	return dara.Validate(s)
}
