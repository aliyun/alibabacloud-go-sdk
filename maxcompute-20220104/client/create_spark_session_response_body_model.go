// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSparkSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CreateSparkSessionResponseBodyData) *CreateSparkSessionResponseBody
	GetData() *CreateSparkSessionResponseBodyData
	SetErrorCode(v string) *CreateSparkSessionResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *CreateSparkSessionResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *CreateSparkSessionResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *CreateSparkSessionResponseBody
	GetRequestId() *string
}

type CreateSparkSessionResponseBody struct {
	// The ticket for the asynchronous creation request.
	Data *CreateSparkSessionResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the API request fails.
	//
	// example:
	//
	// Bad Request
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the API request fails.
	//
	// example:
	//
	// Invalid request parameter.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the API request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request.
	//
	// example:
	//
	// 688003E1-D1B4-5468-957E-2FFB3AC8D79B
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateSparkSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateSparkSessionResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSparkSessionResponseBody) GetData() *CreateSparkSessionResponseBodyData {
	return s.Data
}

func (s *CreateSparkSessionResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CreateSparkSessionResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *CreateSparkSessionResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *CreateSparkSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateSparkSessionResponseBody) SetData(v *CreateSparkSessionResponseBodyData) *CreateSparkSessionResponseBody {
	s.Data = v
	return s
}

func (s *CreateSparkSessionResponseBody) SetErrorCode(v string) *CreateSparkSessionResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateSparkSessionResponseBody) SetErrorMsg(v string) *CreateSparkSessionResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *CreateSparkSessionResponseBody) SetHttpCode(v int32) *CreateSparkSessionResponseBody {
	s.HttpCode = &v
	return s
}

func (s *CreateSparkSessionResponseBody) SetRequestId(v string) *CreateSparkSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateSparkSessionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateSparkSessionResponseBodyData struct {
	// The ticket ID of the creation request. Pass this value when you call GetSparkSession.
	//
	// example:
	//
	// 3f82546c-fc23-49cb-97b9-001d69cc5218
	TicketId *string `json:"ticketId,omitempty" xml:"ticketId,omitempty"`
}

func (s CreateSparkSessionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateSparkSessionResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateSparkSessionResponseBodyData) GetTicketId() *string {
	return s.TicketId
}

func (s *CreateSparkSessionResponseBodyData) SetTicketId(v string) *CreateSparkSessionResponseBodyData {
	s.TicketId = &v
	return s
}

func (s *CreateSparkSessionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
