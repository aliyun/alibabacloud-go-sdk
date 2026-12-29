// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateContextDatabaseSyncJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateContextDatabaseSyncJobResponseBody
	GetCode() *string
	SetData(v *CreateContextDatabaseSyncJobResponseBodyData) *CreateContextDatabaseSyncJobResponseBody
	GetData() *CreateContextDatabaseSyncJobResponseBodyData
	SetHttpStatusCode(v int64) *CreateContextDatabaseSyncJobResponseBody
	GetHttpStatusCode() *int64
	SetMessage(v string) *CreateContextDatabaseSyncJobResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateContextDatabaseSyncJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateContextDatabaseSyncJobResponseBody
	GetSuccess() *bool
}

type CreateContextDatabaseSyncJobResponseBody struct {
	// The error code.
	//
	// example:
	//
	// Sample value
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	Data *CreateContextDatabaseSyncJobResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 1
	HttpStatusCode *int64 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The message.
	//
	// example:
	//
	// Sample value
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// id-001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateContextDatabaseSyncJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateContextDatabaseSyncJobResponseBody) GoString() string {
	return s.String()
}

func (s *CreateContextDatabaseSyncJobResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateContextDatabaseSyncJobResponseBody) GetData() *CreateContextDatabaseSyncJobResponseBodyData {
	return s.Data
}

func (s *CreateContextDatabaseSyncJobResponseBody) GetHttpStatusCode() *int64 {
	return s.HttpStatusCode
}

func (s *CreateContextDatabaseSyncJobResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateContextDatabaseSyncJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateContextDatabaseSyncJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateContextDatabaseSyncJobResponseBody) SetCode(v string) *CreateContextDatabaseSyncJobResponseBody {
	s.Code = &v
	return s
}

func (s *CreateContextDatabaseSyncJobResponseBody) SetData(v *CreateContextDatabaseSyncJobResponseBodyData) *CreateContextDatabaseSyncJobResponseBody {
	s.Data = v
	return s
}

func (s *CreateContextDatabaseSyncJobResponseBody) SetHttpStatusCode(v int64) *CreateContextDatabaseSyncJobResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateContextDatabaseSyncJobResponseBody) SetMessage(v string) *CreateContextDatabaseSyncJobResponseBody {
	s.Message = &v
	return s
}

func (s *CreateContextDatabaseSyncJobResponseBody) SetRequestId(v string) *CreateContextDatabaseSyncJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateContextDatabaseSyncJobResponseBody) SetSuccess(v bool) *CreateContextDatabaseSyncJobResponseBody {
	s.Success = &v
	return s
}

func (s *CreateContextDatabaseSyncJobResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateContextDatabaseSyncJobResponseBodyData struct {
	// The task ID, which is a system-generated UUID.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
}

func (s CreateContextDatabaseSyncJobResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateContextDatabaseSyncJobResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateContextDatabaseSyncJobResponseBodyData) GetId() *string {
	return s.Id
}

func (s *CreateContextDatabaseSyncJobResponseBodyData) SetId(v string) *CreateContextDatabaseSyncJobResponseBodyData {
	s.Id = &v
	return s
}

func (s *CreateContextDatabaseSyncJobResponseBodyData) Validate() error {
	return dara.Validate(s)
}
