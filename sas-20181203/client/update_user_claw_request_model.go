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
	// example:
	//
	// sk-demo****
	ApiKey *string `json:"ApiKey,omitempty" xml:"ApiKey,omitempty"`
	// example:
	//
	// b7e2f9a4c1d84e6f9a0b3c5d7e8f1a2b
	ClawId *string `json:"ClawId,omitempty" xml:"ClawId,omitempty"`
	// example:
	//
	// demo-description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// example:
	//
	// qwen-plus
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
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
