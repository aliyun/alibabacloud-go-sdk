// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateUserClawRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApiKey(v string) *UpdateUserClawRequest
	GetApiKey() *string
	SetClawId(v string) *UpdateUserClawRequest
	GetClawId() *string
	SetDescription(v string) *UpdateUserClawRequest
	GetDescription() *string
	SetModel(v string) *UpdateUserClawRequest
	GetModel() *string
	SetWhiteIp(v string) *UpdateUserClawRequest
	GetWhiteIp() *string
}

type UpdateUserClawRequest struct {
	// The new API key for the model service. This parameter is optional. If specified, the API key is updated, encrypted, stored, and pushed to running instances to take effect. If left empty or unspecified, the original value is retained.
	//
	// example:
	//
	// sk-demo****
	ApiKey *string `json:"ApiKey,omitempty" xml:"ApiKey,omitempty"`
	// The unique ID of the SasClaw instance to be updated. The ID is a 32-character hexadecimal UUID without hyphens. This parameter is required. If this parameter is empty, a PARAM_ERROR error is returned. If the instance does not exist or does not belong to the current account, a NOT_FOUND error is returned. If the instance is not in the RUNNING state, an INVALID_STATUS error is returned.
	//
	// example:
	//
	// b7e2f9a4c1d84e6f9a0b3c5d7e8f1a2b
	ClawId *string `json:"ClawId,omitempty" xml:"ClawId,omitempty"`
	// The new description or remark for the instance. This parameter is optional. If specified, the description is updated. The default value upon creation is a hyphen (-). If unspecified, the original value is retained.
	//
	// example:
	//
	// demo-description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The new model name. This parameter is optional. If specified, the model name is updated and pushed to running instances along with the API key to take effect. If left empty or unspecified, the original value is retained.
	//
	// example:
	//
	// qwen-plus
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The new source CIDR block for the security group whitelist, which is used to allow access to the instance from source IP addresses. This parameter is optional. If specified, the CIDR block is updated and the security group whitelist rules of the instance are synchronized. If unspecified, the original value is retained.
	//
	// example:
	//
	// 1.2.XX.XX
	WhiteIp *string `json:"WhiteIp,omitempty" xml:"WhiteIp,omitempty"`
}

func (s UpdateUserClawRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateUserClawRequest) GoString() string {
	return s.String()
}

func (s *UpdateUserClawRequest) GetApiKey() *string {
	return s.ApiKey
}

func (s *UpdateUserClawRequest) GetClawId() *string {
	return s.ClawId
}

func (s *UpdateUserClawRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateUserClawRequest) GetModel() *string {
	return s.Model
}

func (s *UpdateUserClawRequest) GetWhiteIp() *string {
	return s.WhiteIp
}

func (s *UpdateUserClawRequest) SetApiKey(v string) *UpdateUserClawRequest {
	s.ApiKey = &v
	return s
}

func (s *UpdateUserClawRequest) SetClawId(v string) *UpdateUserClawRequest {
	s.ClawId = &v
	return s
}

func (s *UpdateUserClawRequest) SetDescription(v string) *UpdateUserClawRequest {
	s.Description = &v
	return s
}

func (s *UpdateUserClawRequest) SetModel(v string) *UpdateUserClawRequest {
	s.Model = &v
	return s
}

func (s *UpdateUserClawRequest) SetWhiteIp(v string) *UpdateUserClawRequest {
	s.WhiteIp = &v
	return s
}

func (s *UpdateUserClawRequest) Validate() error {
	return dara.Validate(s)
}
