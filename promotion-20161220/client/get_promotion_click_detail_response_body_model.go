// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPromotionClickDetailResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetClickKey(v int32) *GetPromotionClickDetailResponseBody
	GetClickKey() *int32
	SetClickType(v int32) *GetPromotionClickDetailResponseBody
	GetClickType() *int32
	SetClickUrl(v string) *GetPromotionClickDetailResponseBody
	GetClickUrl() *string
	SetCode(v string) *GetPromotionClickDetailResponseBody
	GetCode() *string
	SetEventName(v string) *GetPromotionClickDetailResponseBody
	GetEventName() *string
	SetId(v int32) *GetPromotionClickDetailResponseBody
	GetId() *int32
	SetMedia(v string) *GetPromotionClickDetailResponseBody
	GetMedia() *string
	SetMediaType(v string) *GetPromotionClickDetailResponseBody
	GetMediaType() *string
	SetMsg(v string) *GetPromotionClickDetailResponseBody
	GetMsg() *string
	SetNiche(v string) *GetPromotionClickDetailResponseBody
	GetNiche() *string
}

type GetPromotionClickDetailResponseBody struct {
	ClickKey  *int32  `json:"clickKey,omitempty" xml:"clickKey,omitempty"`
	ClickType *int32  `json:"clickType,omitempty" xml:"clickType,omitempty"`
	ClickUrl  *string `json:"clickUrl,omitempty" xml:"clickUrl,omitempty"`
	Code      *string `json:"code,omitempty" xml:"code,omitempty"`
	EventName *string `json:"eventName,omitempty" xml:"eventName,omitempty"`
	Id        *int32  `json:"id,omitempty" xml:"id,omitempty"`
	Media     *string `json:"media,omitempty" xml:"media,omitempty"`
	MediaType *string `json:"mediaType,omitempty" xml:"mediaType,omitempty"`
	Msg       *string `json:"msg,omitempty" xml:"msg,omitempty"`
	Niche     *string `json:"niche,omitempty" xml:"niche,omitempty"`
}

func (s GetPromotionClickDetailResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetPromotionClickDetailResponseBody) GoString() string {
	return s.String()
}

func (s *GetPromotionClickDetailResponseBody) GetClickKey() *int32 {
	return s.ClickKey
}

func (s *GetPromotionClickDetailResponseBody) GetClickType() *int32 {
	return s.ClickType
}

func (s *GetPromotionClickDetailResponseBody) GetClickUrl() *string {
	return s.ClickUrl
}

func (s *GetPromotionClickDetailResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetPromotionClickDetailResponseBody) GetEventName() *string {
	return s.EventName
}

func (s *GetPromotionClickDetailResponseBody) GetId() *int32 {
	return s.Id
}

func (s *GetPromotionClickDetailResponseBody) GetMedia() *string {
	return s.Media
}

func (s *GetPromotionClickDetailResponseBody) GetMediaType() *string {
	return s.MediaType
}

func (s *GetPromotionClickDetailResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *GetPromotionClickDetailResponseBody) GetNiche() *string {
	return s.Niche
}

func (s *GetPromotionClickDetailResponseBody) SetClickKey(v int32) *GetPromotionClickDetailResponseBody {
	s.ClickKey = &v
	return s
}

func (s *GetPromotionClickDetailResponseBody) SetClickType(v int32) *GetPromotionClickDetailResponseBody {
	s.ClickType = &v
	return s
}

func (s *GetPromotionClickDetailResponseBody) SetClickUrl(v string) *GetPromotionClickDetailResponseBody {
	s.ClickUrl = &v
	return s
}

func (s *GetPromotionClickDetailResponseBody) SetCode(v string) *GetPromotionClickDetailResponseBody {
	s.Code = &v
	return s
}

func (s *GetPromotionClickDetailResponseBody) SetEventName(v string) *GetPromotionClickDetailResponseBody {
	s.EventName = &v
	return s
}

func (s *GetPromotionClickDetailResponseBody) SetId(v int32) *GetPromotionClickDetailResponseBody {
	s.Id = &v
	return s
}

func (s *GetPromotionClickDetailResponseBody) SetMedia(v string) *GetPromotionClickDetailResponseBody {
	s.Media = &v
	return s
}

func (s *GetPromotionClickDetailResponseBody) SetMediaType(v string) *GetPromotionClickDetailResponseBody {
	s.MediaType = &v
	return s
}

func (s *GetPromotionClickDetailResponseBody) SetMsg(v string) *GetPromotionClickDetailResponseBody {
	s.Msg = &v
	return s
}

func (s *GetPromotionClickDetailResponseBody) SetNiche(v string) *GetPromotionClickDetailResponseBody {
	s.Niche = &v
	return s
}

func (s *GetPromotionClickDetailResponseBody) Validate() error {
	return dara.Validate(s)
}
