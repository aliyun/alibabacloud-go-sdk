// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPushGitResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetPushGitResultResponseBodyData) *GetPushGitResultResponseBody
	GetData() *GetPushGitResultResponseBodyData
	SetErrorCode(v string) *GetPushGitResultResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *GetPushGitResultResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *GetPushGitResultResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetPushGitResultResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetPushGitResultResponseBody
	GetSuccess() *bool
}

type GetPushGitResultResponseBody struct {
	// The result of the asynchronous Git push operation.
	Data *GetPushGitResultResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The business status code, which is uniformly set to 200. The success field indicates whether the business request is successful.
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

func (s GetPushGitResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetPushGitResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetPushGitResultResponseBody) GetData() *GetPushGitResultResponseBodyData {
	return s.Data
}

func (s *GetPushGitResultResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetPushGitResultResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetPushGitResultResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetPushGitResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetPushGitResultResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetPushGitResultResponseBody) SetData(v *GetPushGitResultResponseBodyData) *GetPushGitResultResponseBody {
	s.Data = v
	return s
}

func (s *GetPushGitResultResponseBody) SetErrorCode(v string) *GetPushGitResultResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetPushGitResultResponseBody) SetErrorMessage(v string) *GetPushGitResultResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetPushGitResultResponseBody) SetHttpCode(v int32) *GetPushGitResultResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetPushGitResultResponseBody) SetRequestId(v string) *GetPushGitResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetPushGitResultResponseBody) SetSuccess(v bool) *GetPushGitResultResponseBody {
	s.Success = &v
	return s
}

func (s *GetPushGitResultResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetPushGitResultResponseBodyData struct {
	// The latest commit ID after the push operation is completed.
	//
	// example:
	//
	// a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8****
	LatestCommitId *string `json:"latestCommitId,omitempty" xml:"latestCommitId,omitempty"`
	// The push operation information.
	//
	// example:
	//
	// Current ticket status is EXECUTING, please wait
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Indicates whether the push operation is successful.
	PushSuccess *bool `json:"pushSuccess,omitempty" xml:"pushSuccess,omitempty"`
	// The ticket status. Valid values: EXECUTING (executing), FINISHED (finished), and FAILED (failed).
	//
	// example:
	//
	// EXECUTING
	TicketStatus *string `json:"ticketStatus,omitempty" xml:"ticketStatus,omitempty"`
}

func (s GetPushGitResultResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetPushGitResultResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetPushGitResultResponseBodyData) GetLatestCommitId() *string {
	return s.LatestCommitId
}

func (s *GetPushGitResultResponseBodyData) GetMessage() *string {
	return s.Message
}

func (s *GetPushGitResultResponseBodyData) GetPushSuccess() *bool {
	return s.PushSuccess
}

func (s *GetPushGitResultResponseBodyData) GetTicketStatus() *string {
	return s.TicketStatus
}

func (s *GetPushGitResultResponseBodyData) SetLatestCommitId(v string) *GetPushGitResultResponseBodyData {
	s.LatestCommitId = &v
	return s
}

func (s *GetPushGitResultResponseBodyData) SetMessage(v string) *GetPushGitResultResponseBodyData {
	s.Message = &v
	return s
}

func (s *GetPushGitResultResponseBodyData) SetPushSuccess(v bool) *GetPushGitResultResponseBodyData {
	s.PushSuccess = &v
	return s
}

func (s *GetPushGitResultResponseBodyData) SetTicketStatus(v string) *GetPushGitResultResponseBodyData {
	s.TicketStatus = &v
	return s
}

func (s *GetPushGitResultResponseBodyData) Validate() error {
	return dara.Validate(s)
}
