// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetIncidentApiGrayStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *GetIncidentApiGrayStatusResponseBody
	GetCode() *int32
	SetData(v *GetIncidentApiGrayStatusResponseBodyData) *GetIncidentApiGrayStatusResponseBody
	GetData() *GetIncidentApiGrayStatusResponseBodyData
	SetMessage(v string) *GetIncidentApiGrayStatusResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetIncidentApiGrayStatusResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetIncidentApiGrayStatusResponseBody
	GetSuccess() *bool
}

type GetIncidentApiGrayStatusResponseBody struct {
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// OpenAPI灰度状态
	Data      *GetIncidentApiGrayStatusResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	Message   *string                                   `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                                   `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                                     `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetIncidentApiGrayStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetIncidentApiGrayStatusResponseBody) GoString() string {
	return s.String()
}

func (s *GetIncidentApiGrayStatusResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *GetIncidentApiGrayStatusResponseBody) GetData() *GetIncidentApiGrayStatusResponseBodyData {
	return s.Data
}

func (s *GetIncidentApiGrayStatusResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetIncidentApiGrayStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetIncidentApiGrayStatusResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetIncidentApiGrayStatusResponseBody) SetCode(v int32) *GetIncidentApiGrayStatusResponseBody {
	s.Code = &v
	return s
}

func (s *GetIncidentApiGrayStatusResponseBody) SetData(v *GetIncidentApiGrayStatusResponseBodyData) *GetIncidentApiGrayStatusResponseBody {
	s.Data = v
	return s
}

func (s *GetIncidentApiGrayStatusResponseBody) SetMessage(v string) *GetIncidentApiGrayStatusResponseBody {
	s.Message = &v
	return s
}

func (s *GetIncidentApiGrayStatusResponseBody) SetRequestId(v string) *GetIncidentApiGrayStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetIncidentApiGrayStatusResponseBody) SetSuccess(v bool) *GetIncidentApiGrayStatusResponseBody {
	s.Success = &v
	return s
}

func (s *GetIncidentApiGrayStatusResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetIncidentApiGrayStatusResponseBodyData struct {
	// 是否在OpenAPI灰度内
	OpenApiEnabled *bool   `json:"OpenApiEnabled,omitempty" xml:"OpenApiEnabled,omitempty"`
	Uid            *string `json:"Uid,omitempty" xml:"Uid,omitempty"`
}

func (s GetIncidentApiGrayStatusResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetIncidentApiGrayStatusResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetIncidentApiGrayStatusResponseBodyData) GetOpenApiEnabled() *bool {
	return s.OpenApiEnabled
}

func (s *GetIncidentApiGrayStatusResponseBodyData) GetUid() *string {
	return s.Uid
}

func (s *GetIncidentApiGrayStatusResponseBodyData) SetOpenApiEnabled(v bool) *GetIncidentApiGrayStatusResponseBodyData {
	s.OpenApiEnabled = &v
	return s
}

func (s *GetIncidentApiGrayStatusResponseBodyData) SetUid(v string) *GetIncidentApiGrayStatusResponseBodyData {
	s.Uid = &v
	return s
}

func (s *GetIncidentApiGrayStatusResponseBodyData) Validate() error {
	return dara.Validate(s)
}
