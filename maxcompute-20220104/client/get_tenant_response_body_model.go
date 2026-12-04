// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetTenantResponseBodyData) *GetTenantResponseBody
	GetData() *GetTenantResponseBodyData
	SetErrorCode(v string) *GetTenantResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetTenantResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetTenantResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetTenantResponseBody
	GetRequestId() *string
}

type GetTenantResponseBody struct {
	// The tenant ID and settings.
	Data *GetTenantResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned if the request fails.
	//
	// example:
	//
	// InvalidArgument
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned if the request fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique ID of the API request. Provide this ID when you troubleshoot API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetTenantResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTenantResponseBody) GoString() string {
	return s.String()
}

func (s *GetTenantResponseBody) GetData() *GetTenantResponseBodyData {
	return s.Data
}

func (s *GetTenantResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetTenantResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetTenantResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetTenantResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTenantResponseBody) SetData(v *GetTenantResponseBodyData) *GetTenantResponseBody {
	s.Data = v
	return s
}

func (s *GetTenantResponseBody) SetErrorCode(v string) *GetTenantResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetTenantResponseBody) SetErrorMsg(v string) *GetTenantResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetTenantResponseBody) SetHttpCode(v int32) *GetTenantResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetTenantResponseBody) SetRequestId(v string) *GetTenantResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTenantResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTenantResponseBodyData struct {
	// The tenant settings. The key represents the setting item, and the value is a Boolean value. true indicates that the setting is enabled, and false indicates that the setting is disabled.
	//
	// example:
	//
	// {"namespaceSchema":true,"openStorage":false}
	Settings map[string]*bool `json:"settings,omitempty" xml:"settings,omitempty"`
	// The MaxCompute tenant ID.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetTenantResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetTenantResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetTenantResponseBodyData) GetSettings() map[string]*bool {
	return s.Settings
}

func (s *GetTenantResponseBodyData) GetTenantId() *string {
	return s.TenantId
}

func (s *GetTenantResponseBodyData) SetSettings(v map[string]*bool) *GetTenantResponseBodyData {
	s.Settings = v
	return s
}

func (s *GetTenantResponseBodyData) SetTenantId(v string) *GetTenantResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetTenantResponseBodyData) Validate() error {
	return dara.Validate(s)
}
