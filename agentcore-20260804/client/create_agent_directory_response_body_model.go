// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentDirectoryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateAgentDirectoryResponseBody
	GetCode() *string
	SetData(v *CreateAgentDirectoryResponseBodyData) *CreateAgentDirectoryResponseBody
	GetData() *CreateAgentDirectoryResponseBodyData
	SetHttpStatusCode(v int32) *CreateAgentDirectoryResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateAgentDirectoryResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateAgentDirectoryResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateAgentDirectoryResponseBody
	GetSuccess() *bool
}

type CreateAgentDirectoryResponseBody struct {
	// The business result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business result of creating an agent file directory.
	Data *CreateAgentDirectoryResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code returned for the operation.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The result message of the call.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request, which can be used to locate the call record.
	//
	// example:
	//
	// req-example
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the call was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateAgentDirectoryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentDirectoryResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAgentDirectoryResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateAgentDirectoryResponseBody) GetData() *CreateAgentDirectoryResponseBodyData {
	return s.Data
}

func (s *CreateAgentDirectoryResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateAgentDirectoryResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateAgentDirectoryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAgentDirectoryResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateAgentDirectoryResponseBody) SetCode(v string) *CreateAgentDirectoryResponseBody {
	s.Code = &v
	return s
}

func (s *CreateAgentDirectoryResponseBody) SetData(v *CreateAgentDirectoryResponseBodyData) *CreateAgentDirectoryResponseBody {
	s.Data = v
	return s
}

func (s *CreateAgentDirectoryResponseBody) SetHttpStatusCode(v int32) *CreateAgentDirectoryResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateAgentDirectoryResponseBody) SetMessage(v string) *CreateAgentDirectoryResponseBody {
	s.Message = &v
	return s
}

func (s *CreateAgentDirectoryResponseBody) SetRequestId(v string) *CreateAgentDirectoryResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAgentDirectoryResponseBody) SetSuccess(v bool) *CreateAgentDirectoryResponseBody {
	s.Success = &v
	return s
}

func (s *CreateAgentDirectoryResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAgentDirectoryResponseBodyData struct {
	// The type of the entry. FILE indicates a file, and DIRECTORY indicates a directory.
	//
	// example:
	//
	// DIRECTORY
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The full path of the new directory in the selected file space.
	//
	// example:
	//
	// /data/archive/
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
}

func (s CreateAgentDirectoryResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentDirectoryResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateAgentDirectoryResponseBodyData) GetKind() *string {
	return s.Kind
}

func (s *CreateAgentDirectoryResponseBodyData) GetPath() *string {
	return s.Path
}

func (s *CreateAgentDirectoryResponseBodyData) SetKind(v string) *CreateAgentDirectoryResponseBodyData {
	s.Kind = &v
	return s
}

func (s *CreateAgentDirectoryResponseBodyData) SetPath(v string) *CreateAgentDirectoryResponseBodyData {
	s.Path = &v
	return s
}

func (s *CreateAgentDirectoryResponseBodyData) Validate() error {
	return dara.Validate(s)
}
