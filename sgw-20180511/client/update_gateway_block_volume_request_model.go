// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGatewayBlockVolumeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChapEnabled(v bool) *UpdateGatewayBlockVolumeRequest
	GetChapEnabled() *bool
	SetChapInPassword(v string) *UpdateGatewayBlockVolumeRequest
	GetChapInPassword() *string
	SetChapInUser(v string) *UpdateGatewayBlockVolumeRequest
	GetChapInUser() *string
	SetGatewayId(v string) *UpdateGatewayBlockVolumeRequest
	GetGatewayId() *string
	SetIndexId(v string) *UpdateGatewayBlockVolumeRequest
	GetIndexId() *string
	SetSecurityToken(v string) *UpdateGatewayBlockVolumeRequest
	GetSecurityToken() *string
	SetSize(v int64) *UpdateGatewayBlockVolumeRequest
	GetSize() *int64
}

type UpdateGatewayBlockVolumeRequest struct {
	// Specifies whether to enable Challenge-Handshake Authentication Protocol (CHAP) authentication for the iSCSI volume. Inbound CHAP is supported. Valid values:
	//
	// - false (default): CHAP authentication is disabled.
	//
	// - true: CHAP authentication is enabled.
	//
	// example:
	//
	// false
	ChapEnabled *bool `json:"ChapEnabled,omitempty" xml:"ChapEnabled,omitempty"`
	// The password for inbound CHAP authentication when CHAP authentication is enabled for the iSCSI volume. The password must be 12 to 16 characters in length and can contain letters, digits, and the following special characters: !, @, #, $, %, ^, &, and \*.
	//
	// > This parameter is invalid when CHAP authentication is disabled.
	//
	// example:
	//
	// ChapInPassword
	ChapInPassword *string `json:"ChapInPassword,omitempty" xml:"ChapInPassword,omitempty"`
	// The username for inbound CHAP authentication when CHAP authentication is enabled for the iSCSI volume. The username must be 1 to 32 characters in length and can contain letters and digits.
	//
	// > This parameter is invalid when CHAP authentication is disabled.
	//
	// example:
	//
	// user
	ChapInUser *string `json:"ChapInUser,omitempty" xml:"ChapInUser,omitempty"`
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwbvq***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The index ID. You can call the DescribeGatewayBlockVolumes operation to query the index ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// NFSalex***
	IndexId       *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The size of the block volume. Unit: GB. Valid values: 1 to 262144. Default value: 100.
	//
	// > This parameter is invalid when recovery is enabled.
	//
	// example:
	//
	// 100
	Size *int64 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s UpdateGatewayBlockVolumeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateGatewayBlockVolumeRequest) GoString() string {
	return s.String()
}

func (s *UpdateGatewayBlockVolumeRequest) GetChapEnabled() *bool {
	return s.ChapEnabled
}

func (s *UpdateGatewayBlockVolumeRequest) GetChapInPassword() *string {
	return s.ChapInPassword
}

func (s *UpdateGatewayBlockVolumeRequest) GetChapInUser() *string {
	return s.ChapInUser
}

func (s *UpdateGatewayBlockVolumeRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *UpdateGatewayBlockVolumeRequest) GetIndexId() *string {
	return s.IndexId
}

func (s *UpdateGatewayBlockVolumeRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *UpdateGatewayBlockVolumeRequest) GetSize() *int64 {
	return s.Size
}

func (s *UpdateGatewayBlockVolumeRequest) SetChapEnabled(v bool) *UpdateGatewayBlockVolumeRequest {
	s.ChapEnabled = &v
	return s
}

func (s *UpdateGatewayBlockVolumeRequest) SetChapInPassword(v string) *UpdateGatewayBlockVolumeRequest {
	s.ChapInPassword = &v
	return s
}

func (s *UpdateGatewayBlockVolumeRequest) SetChapInUser(v string) *UpdateGatewayBlockVolumeRequest {
	s.ChapInUser = &v
	return s
}

func (s *UpdateGatewayBlockVolumeRequest) SetGatewayId(v string) *UpdateGatewayBlockVolumeRequest {
	s.GatewayId = &v
	return s
}

func (s *UpdateGatewayBlockVolumeRequest) SetIndexId(v string) *UpdateGatewayBlockVolumeRequest {
	s.IndexId = &v
	return s
}

func (s *UpdateGatewayBlockVolumeRequest) SetSecurityToken(v string) *UpdateGatewayBlockVolumeRequest {
	s.SecurityToken = &v
	return s
}

func (s *UpdateGatewayBlockVolumeRequest) SetSize(v int64) *UpdateGatewayBlockVolumeRequest {
	s.Size = &v
	return s
}

func (s *UpdateGatewayBlockVolumeRequest) Validate() error {
	return dara.Validate(s)
}
