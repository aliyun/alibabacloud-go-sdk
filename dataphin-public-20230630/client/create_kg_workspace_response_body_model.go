// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKgWorkspaceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateKgWorkspaceResponseBody
	GetCode() *string
	SetData(v string) *CreateKgWorkspaceResponseBody
	GetData() *string
	SetHttpStatusCode(v int32) *CreateKgWorkspaceResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateKgWorkspaceResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateKgWorkspaceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateKgWorkspaceResponseBody
	GetSuccess() *bool
}

type CreateKgWorkspaceResponseBody struct {
	// The backend response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The ID of the created knowledge graph workspace.
	//
	// example:
	//
	// wk123456
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The details of the backend exception.
	//
	// example:
	//
	// internal error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 82E78D6B-AA8F-1FEF-8AA3-5C9DA2A79140
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateKgWorkspaceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateKgWorkspaceResponseBody) GoString() string {
	return s.String()
}

func (s *CreateKgWorkspaceResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateKgWorkspaceResponseBody) GetData() *string {
	return s.Data
}

func (s *CreateKgWorkspaceResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateKgWorkspaceResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateKgWorkspaceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateKgWorkspaceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateKgWorkspaceResponseBody) SetCode(v string) *CreateKgWorkspaceResponseBody {
	s.Code = &v
	return s
}

func (s *CreateKgWorkspaceResponseBody) SetData(v string) *CreateKgWorkspaceResponseBody {
	s.Data = &v
	return s
}

func (s *CreateKgWorkspaceResponseBody) SetHttpStatusCode(v int32) *CreateKgWorkspaceResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateKgWorkspaceResponseBody) SetMessage(v string) *CreateKgWorkspaceResponseBody {
	s.Message = &v
	return s
}

func (s *CreateKgWorkspaceResponseBody) SetRequestId(v string) *CreateKgWorkspaceResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateKgWorkspaceResponseBody) SetSuccess(v bool) *CreateKgWorkspaceResponseBody {
	s.Success = &v
	return s
}

func (s *CreateKgWorkspaceResponseBody) Validate() error {
	return dara.Validate(s)
}
