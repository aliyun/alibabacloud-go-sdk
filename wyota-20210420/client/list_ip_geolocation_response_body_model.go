// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIpGeolocationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListIpGeolocationResponseBody
	GetCode() *string
	SetData(v *ListIpGeolocationResponseBodyData) *ListIpGeolocationResponseBody
	GetData() *ListIpGeolocationResponseBodyData
	SetHttpStatusCode(v int32) *ListIpGeolocationResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListIpGeolocationResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListIpGeolocationResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListIpGeolocationResponseBody
	GetSuccess() *bool
}

type ListIpGeolocationResponseBody struct {
	// The status code that indicates the business processing result. You can use this code along with the error message for troubleshooting when a call fails.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The query result for the location of the public IP address of the terminal.
	Data *ListIpGeolocationResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// Indicates whether the call is successful. Valid values: true: The call is successful. false: The call failed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListIpGeolocationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListIpGeolocationResponseBody) GoString() string {
	return s.String()
}

func (s *ListIpGeolocationResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListIpGeolocationResponseBody) GetData() *ListIpGeolocationResponseBodyData {
	return s.Data
}

func (s *ListIpGeolocationResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListIpGeolocationResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListIpGeolocationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListIpGeolocationResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListIpGeolocationResponseBody) SetCode(v string) *ListIpGeolocationResponseBody {
	s.Code = &v
	return s
}

func (s *ListIpGeolocationResponseBody) SetData(v *ListIpGeolocationResponseBodyData) *ListIpGeolocationResponseBody {
	s.Data = v
	return s
}

func (s *ListIpGeolocationResponseBody) SetHttpStatusCode(v int32) *ListIpGeolocationResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListIpGeolocationResponseBody) SetMessage(v string) *ListIpGeolocationResponseBody {
	s.Message = &v
	return s
}

func (s *ListIpGeolocationResponseBody) SetRequestId(v string) *ListIpGeolocationResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListIpGeolocationResponseBody) SetSuccess(v bool) *ListIpGeolocationResponseBody {
	s.Success = &v
	return s
}

func (s *ListIpGeolocationResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListIpGeolocationResponseBodyData struct {
	// The list of locations for the public IP addresses of terminals.
	LocationLists []*string `json:"LocationLists,omitempty" xml:"LocationLists,omitempty" type:"Repeated"`
}

func (s ListIpGeolocationResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListIpGeolocationResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListIpGeolocationResponseBodyData) GetLocationLists() []*string {
	return s.LocationLists
}

func (s *ListIpGeolocationResponseBodyData) SetLocationLists(v []*string) *ListIpGeolocationResponseBodyData {
	s.LocationLists = v
	return s
}

func (s *ListIpGeolocationResponseBodyData) Validate() error {
	return dara.Validate(s)
}
