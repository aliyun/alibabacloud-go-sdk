// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckTenantCustomDomainResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CheckTenantCustomDomainResponseBody
	GetCode() *string
	SetData(v *CheckTenantCustomDomainResponseBodyData) *CheckTenantCustomDomainResponseBody
	GetData() *CheckTenantCustomDomainResponseBodyData
	SetHttpStatusCode(v int32) *CheckTenantCustomDomainResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CheckTenantCustomDomainResponseBody
	GetMessage() *string
	SetRequestId(v string) *CheckTenantCustomDomainResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CheckTenantCustomDomainResponseBody
	GetSuccess() *bool
}

type CheckTenantCustomDomainResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can use this code and the error message for troubleshooting.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The query results for the custom domain name enablement status.
	Data *CheckTenantCustomDomainResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// The request ID used to trace the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CheckTenantCustomDomainResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CheckTenantCustomDomainResponseBody) GoString() string {
	return s.String()
}

func (s *CheckTenantCustomDomainResponseBody) GetCode() *string {
	return s.Code
}

func (s *CheckTenantCustomDomainResponseBody) GetData() *CheckTenantCustomDomainResponseBodyData {
	return s.Data
}

func (s *CheckTenantCustomDomainResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CheckTenantCustomDomainResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CheckTenantCustomDomainResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CheckTenantCustomDomainResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CheckTenantCustomDomainResponseBody) SetCode(v string) *CheckTenantCustomDomainResponseBody {
	s.Code = &v
	return s
}

func (s *CheckTenantCustomDomainResponseBody) SetData(v *CheckTenantCustomDomainResponseBodyData) *CheckTenantCustomDomainResponseBody {
	s.Data = v
	return s
}

func (s *CheckTenantCustomDomainResponseBody) SetHttpStatusCode(v int32) *CheckTenantCustomDomainResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CheckTenantCustomDomainResponseBody) SetMessage(v string) *CheckTenantCustomDomainResponseBody {
	s.Message = &v
	return s
}

func (s *CheckTenantCustomDomainResponseBody) SetRequestId(v string) *CheckTenantCustomDomainResponseBody {
	s.RequestId = &v
	return s
}

func (s *CheckTenantCustomDomainResponseBody) SetSuccess(v bool) *CheckTenantCustomDomainResponseBody {
	s.Success = &v
	return s
}

func (s *CheckTenantCustomDomainResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CheckTenantCustomDomainResponseBodyData struct {
	// Indicates whether custom domain names are enabled.
	EnabledCustomDomain *bool `json:"EnabledCustomDomain,omitempty" xml:"EnabledCustomDomain,omitempty"`
}

func (s CheckTenantCustomDomainResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CheckTenantCustomDomainResponseBodyData) GoString() string {
	return s.String()
}

func (s *CheckTenantCustomDomainResponseBodyData) GetEnabledCustomDomain() *bool {
	return s.EnabledCustomDomain
}

func (s *CheckTenantCustomDomainResponseBodyData) SetEnabledCustomDomain(v bool) *CheckTenantCustomDomainResponseBodyData {
	s.EnabledCustomDomain = &v
	return s
}

func (s *CheckTenantCustomDomainResponseBodyData) Validate() error {
	return dara.Validate(s)
}
