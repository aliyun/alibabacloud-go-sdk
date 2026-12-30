// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPromotionClickDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChannel(v string) *GetPromotionClickDetailRequest
	GetChannel() *string
	SetNeedToDecrypt(v string) *GetPromotionClickDetailRequest
	GetNeedToDecrypt() *string
}

type GetPromotionClickDetailRequest struct {
	// This parameter is required.
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// This parameter is required.
	NeedToDecrypt *string `json:"needToDecrypt,omitempty" xml:"needToDecrypt,omitempty"`
}

func (s GetPromotionClickDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetPromotionClickDetailRequest) GoString() string {
	return s.String()
}

func (s *GetPromotionClickDetailRequest) GetChannel() *string {
	return s.Channel
}

func (s *GetPromotionClickDetailRequest) GetNeedToDecrypt() *string {
	return s.NeedToDecrypt
}

func (s *GetPromotionClickDetailRequest) SetChannel(v string) *GetPromotionClickDetailRequest {
	s.Channel = &v
	return s
}

func (s *GetPromotionClickDetailRequest) SetNeedToDecrypt(v string) *GetPromotionClickDetailRequest {
	s.NeedToDecrypt = &v
	return s
}

func (s *GetPromotionClickDetailRequest) Validate() error {
	return dara.Validate(s)
}
