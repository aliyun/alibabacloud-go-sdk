// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadBindDevicesTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DownloadBindDevicesTemplateResponseBody
	GetCode() *string
	SetData(v *DownloadBindDevicesTemplateResponseBodyData) *DownloadBindDevicesTemplateResponseBody
	GetData() *DownloadBindDevicesTemplateResponseBodyData
	SetHttpStatusCode(v int32) *DownloadBindDevicesTemplateResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DownloadBindDevicesTemplateResponseBody
	GetMessage() *string
	SetRequestId(v string) *DownloadBindDevicesTemplateResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DownloadBindDevicesTemplateResponseBody
	GetSuccess() *bool
}

type DownloadBindDevicesTemplateResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can use this code along with the error message for troubleshooting.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The template download result.
	Data *DownloadBindDevicesTemplateResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 400
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// parameter error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID, which is used to trace the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. true indicates success, and false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DownloadBindDevicesTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DownloadBindDevicesTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *DownloadBindDevicesTemplateResponseBody) GetCode() *string {
	return s.Code
}

func (s *DownloadBindDevicesTemplateResponseBody) GetData() *DownloadBindDevicesTemplateResponseBodyData {
	return s.Data
}

func (s *DownloadBindDevicesTemplateResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DownloadBindDevicesTemplateResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DownloadBindDevicesTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DownloadBindDevicesTemplateResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DownloadBindDevicesTemplateResponseBody) SetCode(v string) *DownloadBindDevicesTemplateResponseBody {
	s.Code = &v
	return s
}

func (s *DownloadBindDevicesTemplateResponseBody) SetData(v *DownloadBindDevicesTemplateResponseBodyData) *DownloadBindDevicesTemplateResponseBody {
	s.Data = v
	return s
}

func (s *DownloadBindDevicesTemplateResponseBody) SetHttpStatusCode(v int32) *DownloadBindDevicesTemplateResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DownloadBindDevicesTemplateResponseBody) SetMessage(v string) *DownloadBindDevicesTemplateResponseBody {
	s.Message = &v
	return s
}

func (s *DownloadBindDevicesTemplateResponseBody) SetRequestId(v string) *DownloadBindDevicesTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *DownloadBindDevicesTemplateResponseBody) SetSuccess(v bool) *DownloadBindDevicesTemplateResponseBody {
	s.Success = &v
	return s
}

func (s *DownloadBindDevicesTemplateResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DownloadBindDevicesTemplateResponseBodyData struct {
	// The download URL of the template for batch importing restricted logon devices.
	//
	// example:
	//
	// https://download.example.com/device-import-template.xlsx
	DownloadUrl *string `json:"DownloadUrl,omitempty" xml:"DownloadUrl,omitempty"`
}

func (s DownloadBindDevicesTemplateResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DownloadBindDevicesTemplateResponseBodyData) GoString() string {
	return s.String()
}

func (s *DownloadBindDevicesTemplateResponseBodyData) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *DownloadBindDevicesTemplateResponseBodyData) SetDownloadUrl(v string) *DownloadBindDevicesTemplateResponseBodyData {
	s.DownloadUrl = &v
	return s
}

func (s *DownloadBindDevicesTemplateResponseBodyData) Validate() error {
	return dara.Validate(s)
}
