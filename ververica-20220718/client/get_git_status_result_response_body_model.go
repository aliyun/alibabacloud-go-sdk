// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitStatusResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetGitStatusResultResponseBodyData) *GetGitStatusResultResponseBody
	GetData() *GetGitStatusResultResponseBodyData
	SetErrorCode(v string) *GetGitStatusResultResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *GetGitStatusResultResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *GetGitStatusResultResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetGitStatusResultResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetGitStatusResultResponseBody
	GetSuccess() *bool
}

type GetGitStatusResultResponseBody struct {
	// The result of the Git status asynchronous operation.
	Data *GetGitStatusResultResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The business status code, which is always 200. The success parameter indicates whether the business request is successful.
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

func (s GetGitStatusResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetGitStatusResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetGitStatusResultResponseBody) GetData() *GetGitStatusResultResponseBodyData {
	return s.Data
}

func (s *GetGitStatusResultResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetGitStatusResultResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetGitStatusResultResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetGitStatusResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetGitStatusResultResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetGitStatusResultResponseBody) SetData(v *GetGitStatusResultResponseBodyData) *GetGitStatusResultResponseBody {
	s.Data = v
	return s
}

func (s *GetGitStatusResultResponseBody) SetErrorCode(v string) *GetGitStatusResultResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetGitStatusResultResponseBody) SetErrorMessage(v string) *GetGitStatusResultResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetGitStatusResultResponseBody) SetHttpCode(v int32) *GetGitStatusResultResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetGitStatusResultResponseBody) SetRequestId(v string) *GetGitStatusResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetGitStatusResultResponseBody) SetSuccess(v bool) *GetGitStatusResultResponseBody {
	s.Success = &v
	return s
}

func (s *GetGitStatusResultResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetGitStatusResultResponseBodyData struct {
	// The diff content between the local and remote repositories. The key is the diff type (ADD, MODIFY, DELETE, RENAME, or COPY), and the value is the list of diff files of this type.
	//
	// example:
	//
	// {"ADD": []}
	Diffs map[string][]*DataDiffsValue `json:"diffs,omitempty" xml:"diffs,omitempty"`
	// The status operation message.
	//
	// example:
	//
	// Current ticket status is EXECUTING, please wait
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Indicates whether the Git status query is successful.
	StatusSuccess *bool `json:"statusSuccess,omitempty" xml:"statusSuccess,omitempty"`
	// The ticket status. Valid values: EXECUTING, FINISHED, and FAILED.
	//
	// example:
	//
	// EXECUTING
	TicketStatus *string `json:"ticketStatus,omitempty" xml:"ticketStatus,omitempty"`
}

func (s GetGitStatusResultResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetGitStatusResultResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetGitStatusResultResponseBodyData) GetDiffs() map[string][]*DataDiffsValue {
	return s.Diffs
}

func (s *GetGitStatusResultResponseBodyData) GetMessage() *string {
	return s.Message
}

func (s *GetGitStatusResultResponseBodyData) GetStatusSuccess() *bool {
	return s.StatusSuccess
}

func (s *GetGitStatusResultResponseBodyData) GetTicketStatus() *string {
	return s.TicketStatus
}

func (s *GetGitStatusResultResponseBodyData) SetDiffs(v map[string][]*DataDiffsValue) *GetGitStatusResultResponseBodyData {
	s.Diffs = v
	return s
}

func (s *GetGitStatusResultResponseBodyData) SetMessage(v string) *GetGitStatusResultResponseBodyData {
	s.Message = &v
	return s
}

func (s *GetGitStatusResultResponseBodyData) SetStatusSuccess(v bool) *GetGitStatusResultResponseBodyData {
	s.StatusSuccess = &v
	return s
}

func (s *GetGitStatusResultResponseBodyData) SetTicketStatus(v string) *GetGitStatusResultResponseBodyData {
	s.TicketStatus = &v
	return s
}

func (s *GetGitStatusResultResponseBodyData) Validate() error {
	return dara.Validate(s)
}
