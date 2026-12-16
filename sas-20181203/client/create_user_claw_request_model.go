// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUserClawRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApiKey(v string) *CreateUserClawRequest
	GetApiKey() *string
	SetModel(v string) *CreateUserClawRequest
	GetModel() *string
	SetWhiteIp(v string) *CreateUserClawRequest
	GetWhiteIp() *string
}

type CreateUserClawRequest struct {
	// The API key for the model service. Optional. If this parameter is empty, the server default value is used. If the default value is also empty, a PARAM_ERROR error is returned. The API key is encrypted before storage.
	//
	// example:
	//
	// sk-demo****
	ApiKey *string `json:"ApiKey,omitempty" xml:"ApiKey,omitempty"`
	// The name of the model. Optional. If this parameter is empty, the server default model is used. If the default model is also empty, a PARAM_ERROR error is returned.
	//
	// example:
	//
	// qwen-plus
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The source CIDR block for the security group whitelist, which allows source IP addresses to access the instance. Optional. Default value: an empty string.
	//
	// example:
	//
	// 1.2.XX.XX
	WhiteIp *string `json:"WhiteIp,omitempty" xml:"WhiteIp,omitempty"`
}

func (s CreateUserClawRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateUserClawRequest) GoString() string {
	return s.String()
}

func (s *CreateUserClawRequest) GetApiKey() *string {
	return s.ApiKey
}

func (s *CreateUserClawRequest) GetModel() *string {
	return s.Model
}

func (s *CreateUserClawRequest) GetWhiteIp() *string {
	return s.WhiteIp
}

func (s *CreateUserClawRequest) SetApiKey(v string) *CreateUserClawRequest {
	s.ApiKey = &v
	return s
}

func (s *CreateUserClawRequest) SetModel(v string) *CreateUserClawRequest {
	s.Model = &v
	return s
}

func (s *CreateUserClawRequest) SetWhiteIp(v string) *CreateUserClawRequest {
	s.WhiteIp = &v
	return s
}

func (s *CreateUserClawRequest) Validate() error {
	return dara.Validate(s)
}
