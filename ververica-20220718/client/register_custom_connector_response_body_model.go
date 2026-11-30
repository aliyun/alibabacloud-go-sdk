// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRegisterCustomConnectorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*Connector) *RegisterCustomConnectorResponseBody
	GetData() []*Connector
	SetErrorCode(v string) *RegisterCustomConnectorResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *RegisterCustomConnectorResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *RegisterCustomConnectorResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *RegisterCustomConnectorResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *RegisterCustomConnectorResponseBody
	GetSuccess() *bool
}

type RegisterCustomConnectorResponseBody struct {
	// If success is true, a list of jobs that meet the conditions is returned. If success is false, a null value is returned.
	Data []*Connector `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// - If success is false, the business error code is returned.
	//
	//
	//
	// - If success is true, a null value is returned.
	//
	// example:
	//
	// ""
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// - If success is false, the business error message is returned.
	//
	// - If success is true, a null value is returned.
	//
	// example:
	//
	// ""
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The business status code. The value is uniformly set to 200. The success parameter indicates whether the business request is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID.
	//
	// example:
	//
	// CBC799F0-AS7S-1D30-8A4F-882ED4DD****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the business request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s RegisterCustomConnectorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RegisterCustomConnectorResponseBody) GoString() string {
	return s.String()
}

func (s *RegisterCustomConnectorResponseBody) GetData() []*Connector {
	return s.Data
}

func (s *RegisterCustomConnectorResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *RegisterCustomConnectorResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *RegisterCustomConnectorResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *RegisterCustomConnectorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RegisterCustomConnectorResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *RegisterCustomConnectorResponseBody) SetData(v []*Connector) *RegisterCustomConnectorResponseBody {
	s.Data = v
	return s
}

func (s *RegisterCustomConnectorResponseBody) SetErrorCode(v string) *RegisterCustomConnectorResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *RegisterCustomConnectorResponseBody) SetErrorMessage(v string) *RegisterCustomConnectorResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *RegisterCustomConnectorResponseBody) SetHttpCode(v int32) *RegisterCustomConnectorResponseBody {
	s.HttpCode = &v
	return s
}

func (s *RegisterCustomConnectorResponseBody) SetRequestId(v string) *RegisterCustomConnectorResponseBody {
	s.RequestId = &v
	return s
}

func (s *RegisterCustomConnectorResponseBody) SetSuccess(v bool) *RegisterCustomConnectorResponseBody {
	s.Success = &v
	return s
}

func (s *RegisterCustomConnectorResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
