// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartContextDatabaseSyncRunResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *StartContextDatabaseSyncRunResponseBody
	GetCode() *string
	SetData(v *StartContextDatabaseSyncRunResponseBodyData) *StartContextDatabaseSyncRunResponseBody
	GetData() *StartContextDatabaseSyncRunResponseBodyData
	SetHttpStatusCode(v int64) *StartContextDatabaseSyncRunResponseBody
	GetHttpStatusCode() *int64
	SetMessage(v string) *StartContextDatabaseSyncRunResponseBody
	GetMessage() *string
	SetRequestId(v string) *StartContextDatabaseSyncRunResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *StartContextDatabaseSyncRunResponseBody
	GetSuccess() *bool
}

type StartContextDatabaseSyncRunResponseBody struct {
	// The error code.
	//
	// example:
	//
	// Example value
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	Data *StartContextDatabaseSyncRunResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// Example value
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

func (s StartContextDatabaseSyncRunResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StartContextDatabaseSyncRunResponseBody) GoString() string {
	return s.String()
}

func (s *StartContextDatabaseSyncRunResponseBody) GetCode() *string {
	return s.Code
}

func (s *StartContextDatabaseSyncRunResponseBody) GetData() *StartContextDatabaseSyncRunResponseBodyData {
	return s.Data
}

func (s *StartContextDatabaseSyncRunResponseBody) GetHttpStatusCode() *int64 {
	return s.HttpStatusCode
}

func (s *StartContextDatabaseSyncRunResponseBody) GetMessage() *string {
	return s.Message
}

func (s *StartContextDatabaseSyncRunResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StartContextDatabaseSyncRunResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *StartContextDatabaseSyncRunResponseBody) SetCode(v string) *StartContextDatabaseSyncRunResponseBody {
	s.Code = &v
	return s
}

func (s *StartContextDatabaseSyncRunResponseBody) SetData(v *StartContextDatabaseSyncRunResponseBodyData) *StartContextDatabaseSyncRunResponseBody {
	s.Data = v
	return s
}

func (s *StartContextDatabaseSyncRunResponseBody) SetHttpStatusCode(v int64) *StartContextDatabaseSyncRunResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *StartContextDatabaseSyncRunResponseBody) SetMessage(v string) *StartContextDatabaseSyncRunResponseBody {
	s.Message = &v
	return s
}

func (s *StartContextDatabaseSyncRunResponseBody) SetRequestId(v string) *StartContextDatabaseSyncRunResponseBody {
	s.RequestId = &v
	return s
}

func (s *StartContextDatabaseSyncRunResponseBody) SetSuccess(v bool) *StartContextDatabaseSyncRunResponseBody {
	s.Success = &v
	return s
}

func (s *StartContextDatabaseSyncRunResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StartContextDatabaseSyncRunResponseBodyData struct {
	// The run ID, which is a system-generated UUID.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
}

func (s StartContextDatabaseSyncRunResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s StartContextDatabaseSyncRunResponseBodyData) GoString() string {
	return s.String()
}

func (s *StartContextDatabaseSyncRunResponseBodyData) GetRunId() *string {
	return s.RunId
}

func (s *StartContextDatabaseSyncRunResponseBodyData) SetRunId(v string) *StartContextDatabaseSyncRunResponseBodyData {
	s.RunId = &v
	return s
}

func (s *StartContextDatabaseSyncRunResponseBodyData) Validate() error {
	return dara.Validate(s)
}
