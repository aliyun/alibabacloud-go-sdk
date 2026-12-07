// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOfficeSiteBindAdminResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetOfficeSiteBindAdminResponseBody
	GetCode() *string
	SetData(v *GetOfficeSiteBindAdminResponseBodyData) *GetOfficeSiteBindAdminResponseBody
	GetData() *GetOfficeSiteBindAdminResponseBodyData
	SetHttpStatusCode(v int32) *GetOfficeSiteBindAdminResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetOfficeSiteBindAdminResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetOfficeSiteBindAdminResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetOfficeSiteBindAdminResponseBody
	GetSuccess() *bool
}

type GetOfficeSiteBindAdminResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can use this code along with the error message for troubleshooting.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The administrator records associated with the workspace.
	Data *GetOfficeSiteBindAdminResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// Indicates whether the call was successful. Valid values:
	//
	// - true: The call was successful.
	//
	// - false: The call failed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetOfficeSiteBindAdminResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetOfficeSiteBindAdminResponseBody) GoString() string {
	return s.String()
}

func (s *GetOfficeSiteBindAdminResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetOfficeSiteBindAdminResponseBody) GetData() *GetOfficeSiteBindAdminResponseBodyData {
	return s.Data
}

func (s *GetOfficeSiteBindAdminResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetOfficeSiteBindAdminResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetOfficeSiteBindAdminResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetOfficeSiteBindAdminResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetOfficeSiteBindAdminResponseBody) SetCode(v string) *GetOfficeSiteBindAdminResponseBody {
	s.Code = &v
	return s
}

func (s *GetOfficeSiteBindAdminResponseBody) SetData(v *GetOfficeSiteBindAdminResponseBodyData) *GetOfficeSiteBindAdminResponseBody {
	s.Data = v
	return s
}

func (s *GetOfficeSiteBindAdminResponseBody) SetHttpStatusCode(v int32) *GetOfficeSiteBindAdminResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetOfficeSiteBindAdminResponseBody) SetMessage(v string) *GetOfficeSiteBindAdminResponseBody {
	s.Message = &v
	return s
}

func (s *GetOfficeSiteBindAdminResponseBody) SetRequestId(v string) *GetOfficeSiteBindAdminResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetOfficeSiteBindAdminResponseBody) SetSuccess(v bool) *GetOfficeSiteBindAdminResponseBody {
	s.Success = &v
	return s
}

func (s *GetOfficeSiteBindAdminResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetOfficeSiteBindAdminResponseBodyData struct {
	// The ID of the administrator user associated with the workspace.
	//
	// example:
	//
	// user-001
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
}

func (s GetOfficeSiteBindAdminResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetOfficeSiteBindAdminResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetOfficeSiteBindAdminResponseBodyData) GetEndUserId() *string {
	return s.EndUserId
}

func (s *GetOfficeSiteBindAdminResponseBodyData) SetEndUserId(v string) *GetOfficeSiteBindAdminResponseBodyData {
	s.EndUserId = &v
	return s
}

func (s *GetOfficeSiteBindAdminResponseBodyData) Validate() error {
	return dara.Validate(s)
}
