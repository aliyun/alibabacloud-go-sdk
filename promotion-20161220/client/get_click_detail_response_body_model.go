// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetClickDetailResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetClickKey(v string) *GetClickDetailResponseBody
	GetClickKey() *string
	SetClickType(v int32) *GetClickDetailResponseBody
	GetClickType() *int32
	SetClickUrl(v string) *GetClickDetailResponseBody
	GetClickUrl() *string
	SetCode(v string) *GetClickDetailResponseBody
	GetCode() *string
	SetEventName(v string) *GetClickDetailResponseBody
	GetEventName() *string
	SetId(v int32) *GetClickDetailResponseBody
	GetId() *int32
	SetMedia(v string) *GetClickDetailResponseBody
	GetMedia() *string
	SetMediaType(v string) *GetClickDetailResponseBody
	GetMediaType() *string
	SetMsg(v string) *GetClickDetailResponseBody
	GetMsg() *string
	SetNiche(v string) *GetClickDetailResponseBody
	GetNiche() *string
}

type GetClickDetailResponseBody struct {
	ClickKey  *string `json:"clickKey,omitempty" xml:"clickKey,omitempty"`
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

func (s GetClickDetailResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetClickDetailResponseBody) GoString() string {
	return s.String()
}

func (s *GetClickDetailResponseBody) GetClickKey() *string {
	return s.ClickKey
}

func (s *GetClickDetailResponseBody) GetClickType() *int32 {
	return s.ClickType
}

func (s *GetClickDetailResponseBody) GetClickUrl() *string {
	return s.ClickUrl
}

func (s *GetClickDetailResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetClickDetailResponseBody) GetEventName() *string {
	return s.EventName
}

func (s *GetClickDetailResponseBody) GetId() *int32 {
	return s.Id
}

func (s *GetClickDetailResponseBody) GetMedia() *string {
	return s.Media
}

func (s *GetClickDetailResponseBody) GetMediaType() *string {
	return s.MediaType
}

func (s *GetClickDetailResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *GetClickDetailResponseBody) GetNiche() *string {
	return s.Niche
}

func (s *GetClickDetailResponseBody) SetClickKey(v string) *GetClickDetailResponseBody {
	s.ClickKey = &v
	return s
}

func (s *GetClickDetailResponseBody) SetClickType(v int32) *GetClickDetailResponseBody {
	s.ClickType = &v
	return s
}

func (s *GetClickDetailResponseBody) SetClickUrl(v string) *GetClickDetailResponseBody {
	s.ClickUrl = &v
	return s
}

func (s *GetClickDetailResponseBody) SetCode(v string) *GetClickDetailResponseBody {
	s.Code = &v
	return s
}

func (s *GetClickDetailResponseBody) SetEventName(v string) *GetClickDetailResponseBody {
	s.EventName = &v
	return s
}

func (s *GetClickDetailResponseBody) SetId(v int32) *GetClickDetailResponseBody {
	s.Id = &v
	return s
}

func (s *GetClickDetailResponseBody) SetMedia(v string) *GetClickDetailResponseBody {
	s.Media = &v
	return s
}

func (s *GetClickDetailResponseBody) SetMediaType(v string) *GetClickDetailResponseBody {
	s.MediaType = &v
	return s
}

func (s *GetClickDetailResponseBody) SetMsg(v string) *GetClickDetailResponseBody {
	s.Msg = &v
	return s
}

func (s *GetClickDetailResponseBody) SetNiche(v string) *GetClickDetailResponseBody {
	s.Niche = &v
	return s
}

func (s *GetClickDetailResponseBody) Validate() error {
	return dara.Validate(s)
}
