// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetGatewayADInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *SetGatewayADInfoRequest
	GetGatewayId() *string
	SetIsEnabled(v bool) *SetGatewayADInfoRequest
	GetIsEnabled() *bool
	SetPassword(v string) *SetGatewayADInfoRequest
	GetPassword() *string
	SetSecurityToken(v string) *SetGatewayADInfoRequest
	GetSecurityToken() *string
	SetServerIp(v string) *SetGatewayADInfoRequest
	GetServerIp() *string
	SetUsername(v string) *SetGatewayADInfoRequest
	GetUsername() *string
}

type SetGatewayADInfoRequest struct {
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwbv****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// Specifies whether to enable the AD server. Valid values:
	//
	// - true: enables the AD server.
	//
	// - false (default): purges the AD server information.
	//
	// 	Notice:
	//
	// - If you want to enable the AD server, all parameters are required.
	//
	// - If you want to disable the AD server, you only need to set IsEnabled to false.
	//
	// </notice>
	//
	// example:
	//
	// true
	IsEnabled *bool `json:"IsEnabled,omitempty" xml:"IsEnabled,omitempty"`
	// The password that is used to connect to the AD server. Valid values:
	//
	// - If IsEnabled is set to false, you can leave this parameter empty.
	//
	// - If IsEnabled is set to true, this parameter is required.
	//
	// example:
	//
	// 12****
	Password      *string `json:"Password,omitempty" xml:"Password,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The IP address of the AD server. Valid values:
	//
	// - If IsEnabled is set to false, you can leave this parameter empty.
	//
	// - If IsEnabled is set to true, this parameter is required. You must enter a valid IP address that consists of digits and periods (.).
	//
	// example:
	//
	// 12.12.x.x
	ServerIp *string `json:"ServerIp,omitempty" xml:"ServerIp,omitempty"`
	// The username that is used to connect to the AD server. Valid values:
	//
	// - If IsEnabled is set to false, you can leave this parameter empty.
	//
	// - If IsEnabled is set to true, this parameter is required.
	//
	// example:
	//
	// ale****
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
}

func (s SetGatewayADInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s SetGatewayADInfoRequest) GoString() string {
	return s.String()
}

func (s *SetGatewayADInfoRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *SetGatewayADInfoRequest) GetIsEnabled() *bool {
	return s.IsEnabled
}

func (s *SetGatewayADInfoRequest) GetPassword() *string {
	return s.Password
}

func (s *SetGatewayADInfoRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *SetGatewayADInfoRequest) GetServerIp() *string {
	return s.ServerIp
}

func (s *SetGatewayADInfoRequest) GetUsername() *string {
	return s.Username
}

func (s *SetGatewayADInfoRequest) SetGatewayId(v string) *SetGatewayADInfoRequest {
	s.GatewayId = &v
	return s
}

func (s *SetGatewayADInfoRequest) SetIsEnabled(v bool) *SetGatewayADInfoRequest {
	s.IsEnabled = &v
	return s
}

func (s *SetGatewayADInfoRequest) SetPassword(v string) *SetGatewayADInfoRequest {
	s.Password = &v
	return s
}

func (s *SetGatewayADInfoRequest) SetSecurityToken(v string) *SetGatewayADInfoRequest {
	s.SecurityToken = &v
	return s
}

func (s *SetGatewayADInfoRequest) SetServerIp(v string) *SetGatewayADInfoRequest {
	s.ServerIp = &v
	return s
}

func (s *SetGatewayADInfoRequest) SetUsername(v string) *SetGatewayADInfoRequest {
	s.Username = &v
	return s
}

func (s *SetGatewayADInfoRequest) Validate() error {
	return dara.Validate(s)
}
