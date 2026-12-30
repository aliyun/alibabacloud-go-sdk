// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetClickDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChannel(v string) *GetClickDetailRequest
	GetChannel() *string
	SetNeedToDecrypt(v bool) *GetClickDetailRequest
	GetNeedToDecrypt() *bool
}

type GetClickDetailRequest struct {
	// This parameter is required.
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// This parameter is required.
	NeedToDecrypt *bool `json:"needToDecrypt,omitempty" xml:"needToDecrypt,omitempty"`
}

func (s GetClickDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetClickDetailRequest) GoString() string {
	return s.String()
}

func (s *GetClickDetailRequest) GetChannel() *string {
	return s.Channel
}

func (s *GetClickDetailRequest) GetNeedToDecrypt() *bool {
	return s.NeedToDecrypt
}

func (s *GetClickDetailRequest) SetChannel(v string) *GetClickDetailRequest {
	s.Channel = &v
	return s
}

func (s *GetClickDetailRequest) SetNeedToDecrypt(v bool) *GetClickDetailRequest {
	s.NeedToDecrypt = &v
	return s
}

func (s *GetClickDetailRequest) Validate() error {
	return dara.Validate(s)
}
