// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetResolveGitConflictResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetResolveGitConflictResultResponseBodyData) *GetResolveGitConflictResultResponseBody
	GetData() *GetResolveGitConflictResultResponseBodyData
	SetErrorCode(v string) *GetResolveGitConflictResultResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *GetResolveGitConflictResultResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *GetResolveGitConflictResultResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetResolveGitConflictResultResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetResolveGitConflictResultResponseBody
	GetSuccess() *bool
}

type GetResolveGitConflictResultResponseBody struct {
	// The result of the asynchronous Git conflict resolution operation.
	Data *GetResolveGitConflictResultResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The business error code. This parameter is not empty when success is false, and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The business error message. This parameter is not empty when success is false, and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The business status code, which is always 200. The success field indicates whether the business request is successful.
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

func (s GetResolveGitConflictResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetResolveGitConflictResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetResolveGitConflictResultResponseBody) GetData() *GetResolveGitConflictResultResponseBodyData {
	return s.Data
}

func (s *GetResolveGitConflictResultResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetResolveGitConflictResultResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetResolveGitConflictResultResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetResolveGitConflictResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetResolveGitConflictResultResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetResolveGitConflictResultResponseBody) SetData(v *GetResolveGitConflictResultResponseBodyData) *GetResolveGitConflictResultResponseBody {
	s.Data = v
	return s
}

func (s *GetResolveGitConflictResultResponseBody) SetErrorCode(v string) *GetResolveGitConflictResultResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetResolveGitConflictResultResponseBody) SetErrorMessage(v string) *GetResolveGitConflictResultResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetResolveGitConflictResultResponseBody) SetHttpCode(v int32) *GetResolveGitConflictResultResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetResolveGitConflictResultResponseBody) SetRequestId(v string) *GetResolveGitConflictResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetResolveGitConflictResultResponseBody) SetSuccess(v bool) *GetResolveGitConflictResultResponseBody {
	s.Success = &v
	return s
}

func (s *GetResolveGitConflictResultResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetResolveGitConflictResultResponseBodyData struct {
	// The list of errors that occur when applying changes to the draft after conflict resolution.
	ApplyChangeDataErrors []*GetResolveGitConflictResultResponseBodyDataApplyChangeDataErrors `json:"applyChangeDataErrors,omitempty" xml:"applyChangeDataErrors,omitempty" type:"Repeated"`
	// The message about the conflict resolution operation.
	//
	// example:
	//
	// Current ticket status is EXECUTING, please wait
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Indicates whether the conflict resolution operation is successful.
	ResolveConflictSuccess *bool `json:"resolveConflictSuccess,omitempty" xml:"resolveConflictSuccess,omitempty"`
	// The ticket status. Valid values:
	//
	// - EXECUTING: The execution is in progress.
	//
	// - FINISHED: The execution is completed.
	//
	// - FAILED: The execution failed.
	//
	// example:
	//
	// EXECUTING
	TicketStatus *string `json:"ticketStatus,omitempty" xml:"ticketStatus,omitempty"`
}

func (s GetResolveGitConflictResultResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetResolveGitConflictResultResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetResolveGitConflictResultResponseBodyData) GetApplyChangeDataErrors() []*GetResolveGitConflictResultResponseBodyDataApplyChangeDataErrors {
	return s.ApplyChangeDataErrors
}

func (s *GetResolveGitConflictResultResponseBodyData) GetMessage() *string {
	return s.Message
}

func (s *GetResolveGitConflictResultResponseBodyData) GetResolveConflictSuccess() *bool {
	return s.ResolveConflictSuccess
}

func (s *GetResolveGitConflictResultResponseBodyData) GetTicketStatus() *string {
	return s.TicketStatus
}

func (s *GetResolveGitConflictResultResponseBodyData) SetApplyChangeDataErrors(v []*GetResolveGitConflictResultResponseBodyDataApplyChangeDataErrors) *GetResolveGitConflictResultResponseBodyData {
	s.ApplyChangeDataErrors = v
	return s
}

func (s *GetResolveGitConflictResultResponseBodyData) SetMessage(v string) *GetResolveGitConflictResultResponseBodyData {
	s.Message = &v
	return s
}

func (s *GetResolveGitConflictResultResponseBodyData) SetResolveConflictSuccess(v bool) *GetResolveGitConflictResultResponseBodyData {
	s.ResolveConflictSuccess = &v
	return s
}

func (s *GetResolveGitConflictResultResponseBodyData) SetTicketStatus(v string) *GetResolveGitConflictResultResponseBodyData {
	s.TicketStatus = &v
	return s
}

func (s *GetResolveGitConflictResultResponseBodyData) Validate() error {
	if s.ApplyChangeDataErrors != nil {
		for _, item := range s.ApplyChangeDataErrors {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetResolveGitConflictResultResponseBodyDataApplyChangeDataErrors struct {
	// The error message.
	//
	// example:
	//
	// Failed to update the draft file
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The path of the file where the error occurred.
	//
	// example:
	//
	// sql/my_job.sql
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
}

func (s GetResolveGitConflictResultResponseBodyDataApplyChangeDataErrors) String() string {
	return dara.Prettify(s)
}

func (s GetResolveGitConflictResultResponseBodyDataApplyChangeDataErrors) GoString() string {
	return s.String()
}

func (s *GetResolveGitConflictResultResponseBodyDataApplyChangeDataErrors) GetMessage() *string {
	return s.Message
}

func (s *GetResolveGitConflictResultResponseBodyDataApplyChangeDataErrors) GetPath() *string {
	return s.Path
}

func (s *GetResolveGitConflictResultResponseBodyDataApplyChangeDataErrors) SetMessage(v string) *GetResolveGitConflictResultResponseBodyDataApplyChangeDataErrors {
	s.Message = &v
	return s
}

func (s *GetResolveGitConflictResultResponseBodyDataApplyChangeDataErrors) SetPath(v string) *GetResolveGitConflictResultResponseBodyDataApplyChangeDataErrors {
	s.Path = &v
	return s
}

func (s *GetResolveGitConflictResultResponseBodyDataApplyChangeDataErrors) Validate() error {
	return dara.Validate(s)
}
