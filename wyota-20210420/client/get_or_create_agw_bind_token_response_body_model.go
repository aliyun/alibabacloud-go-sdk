// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOrCreateAgwBindTokenResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetOrCreateAgwBindTokenResponseBody
	GetCode() *string
	SetData(v *GetOrCreateAgwBindTokenResponseBodyData) *GetOrCreateAgwBindTokenResponseBody
	GetData() *GetOrCreateAgwBindTokenResponseBodyData
	SetHttpStatusCode(v int32) *GetOrCreateAgwBindTokenResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetOrCreateAgwBindTokenResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetOrCreateAgwBindTokenResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetOrCreateAgwBindTokenResponseBody
	GetSuccess() *bool
}

type GetOrCreateAgwBindTokenResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can use this code along with the error message for troubleshooting.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The gateway binding credential for the terminal group.
	Data *GetOrCreateAgwBindTokenResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// The request ID used to locate the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetOrCreateAgwBindTokenResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetOrCreateAgwBindTokenResponseBody) GoString() string {
	return s.String()
}

func (s *GetOrCreateAgwBindTokenResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetOrCreateAgwBindTokenResponseBody) GetData() *GetOrCreateAgwBindTokenResponseBodyData {
	return s.Data
}

func (s *GetOrCreateAgwBindTokenResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetOrCreateAgwBindTokenResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetOrCreateAgwBindTokenResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetOrCreateAgwBindTokenResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetOrCreateAgwBindTokenResponseBody) SetCode(v string) *GetOrCreateAgwBindTokenResponseBody {
	s.Code = &v
	return s
}

func (s *GetOrCreateAgwBindTokenResponseBody) SetData(v *GetOrCreateAgwBindTokenResponseBodyData) *GetOrCreateAgwBindTokenResponseBody {
	s.Data = v
	return s
}

func (s *GetOrCreateAgwBindTokenResponseBody) SetHttpStatusCode(v int32) *GetOrCreateAgwBindTokenResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetOrCreateAgwBindTokenResponseBody) SetMessage(v string) *GetOrCreateAgwBindTokenResponseBody {
	s.Message = &v
	return s
}

func (s *GetOrCreateAgwBindTokenResponseBody) SetRequestId(v string) *GetOrCreateAgwBindTokenResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetOrCreateAgwBindTokenResponseBody) SetSuccess(v bool) *GetOrCreateAgwBindTokenResponseBody {
	s.Success = &v
	return s
}

func (s *GetOrCreateAgwBindTokenResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetOrCreateAgwBindTokenResponseBodyData struct {
	// The expiration time of the credential.
	//
	// example:
	//
	// 2026-12-31 18:30:45:123
	ExpireTime *string `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The binding credential.
	//
	// example:
	//
	// AB12CD
	Ticket *string `json:"Ticket,omitempty" xml:"Ticket,omitempty"`
}

func (s GetOrCreateAgwBindTokenResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetOrCreateAgwBindTokenResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetOrCreateAgwBindTokenResponseBodyData) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *GetOrCreateAgwBindTokenResponseBodyData) GetTicket() *string {
	return s.Ticket
}

func (s *GetOrCreateAgwBindTokenResponseBodyData) SetExpireTime(v string) *GetOrCreateAgwBindTokenResponseBodyData {
	s.ExpireTime = &v
	return s
}

func (s *GetOrCreateAgwBindTokenResponseBodyData) SetTicket(v string) *GetOrCreateAgwBindTokenResponseBodyData {
	s.Ticket = &v
	return s
}

func (s *GetOrCreateAgwBindTokenResponseBodyData) Validate() error {
	return dara.Validate(s)
}
