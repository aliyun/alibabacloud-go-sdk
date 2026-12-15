// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCacheTranslateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CacheTranslateResponseBody
	GetCode() *string
	SetData(v *CacheTranslateResponseBodyData) *CacheTranslateResponseBody
	GetData() *CacheTranslateResponseBodyData
	SetHttpStatusCode(v string) *CacheTranslateResponseBody
	GetHttpStatusCode() *string
	SetMessage(v string) *CacheTranslateResponseBody
	GetMessage() *string
	SetRequestId(v string) *CacheTranslateResponseBody
	GetRequestId() *string
	SetSuccess(v string) *CacheTranslateResponseBody
	GetSuccess() *string
}

type CacheTranslateResponseBody struct {
	Code           *string                         `json:"code,omitempty" xml:"code,omitempty"`
	Data           *CacheTranslateResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	HttpStatusCode *string                         `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	Message        *string                         `json:"message,omitempty" xml:"message,omitempty"`
	RequestId      *string                         `json:"requestId,omitempty" xml:"requestId,omitempty"`
	Success        *string                         `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CacheTranslateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CacheTranslateResponseBody) GoString() string {
	return s.String()
}

func (s *CacheTranslateResponseBody) GetCode() *string {
	return s.Code
}

func (s *CacheTranslateResponseBody) GetData() *CacheTranslateResponseBodyData {
	return s.Data
}

func (s *CacheTranslateResponseBody) GetHttpStatusCode() *string {
	return s.HttpStatusCode
}

func (s *CacheTranslateResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CacheTranslateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CacheTranslateResponseBody) GetSuccess() *string {
	return s.Success
}

func (s *CacheTranslateResponseBody) SetCode(v string) *CacheTranslateResponseBody {
	s.Code = &v
	return s
}

func (s *CacheTranslateResponseBody) SetData(v *CacheTranslateResponseBodyData) *CacheTranslateResponseBody {
	s.Data = v
	return s
}

func (s *CacheTranslateResponseBody) SetHttpStatusCode(v string) *CacheTranslateResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CacheTranslateResponseBody) SetMessage(v string) *CacheTranslateResponseBody {
	s.Message = &v
	return s
}

func (s *CacheTranslateResponseBody) SetRequestId(v string) *CacheTranslateResponseBody {
	s.RequestId = &v
	return s
}

func (s *CacheTranslateResponseBody) SetSuccess(v string) *CacheTranslateResponseBody {
	s.Success = &v
	return s
}

func (s *CacheTranslateResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CacheTranslateResponseBodyData struct {
	Hit        *bool   `json:"hit,omitempty" xml:"hit,omitempty"`
	TargetText *string `json:"targetText,omitempty" xml:"targetText,omitempty"`
	Updated    *bool   `json:"updated,omitempty" xml:"updated,omitempty"`
}

func (s CacheTranslateResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CacheTranslateResponseBodyData) GoString() string {
	return s.String()
}

func (s *CacheTranslateResponseBodyData) GetHit() *bool {
	return s.Hit
}

func (s *CacheTranslateResponseBodyData) GetTargetText() *string {
	return s.TargetText
}

func (s *CacheTranslateResponseBodyData) GetUpdated() *bool {
	return s.Updated
}

func (s *CacheTranslateResponseBodyData) SetHit(v bool) *CacheTranslateResponseBodyData {
	s.Hit = &v
	return s
}

func (s *CacheTranslateResponseBodyData) SetTargetText(v string) *CacheTranslateResponseBodyData {
	s.TargetText = &v
	return s
}

func (s *CacheTranslateResponseBodyData) SetUpdated(v bool) *CacheTranslateResponseBodyData {
	s.Updated = &v
	return s
}

func (s *CacheTranslateResponseBodyData) Validate() error {
	return dara.Validate(s)
}
