// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFetchGitResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *FetchGitResponseBodyData) *FetchGitResponseBody
	GetData() *FetchGitResponseBodyData
	SetErrorCode(v string) *FetchGitResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *FetchGitResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *FetchGitResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *FetchGitResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *FetchGitResponseBody
	GetSuccess() *bool
}

type FetchGitResponseBody struct {
	// The result of the fetch operation.
	Data *FetchGitResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s FetchGitResponseBody) String() string {
	return dara.Prettify(s)
}

func (s FetchGitResponseBody) GoString() string {
	return s.String()
}

func (s *FetchGitResponseBody) GetData() *FetchGitResponseBodyData {
	return s.Data
}

func (s *FetchGitResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *FetchGitResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *FetchGitResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *FetchGitResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *FetchGitResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *FetchGitResponseBody) SetData(v *FetchGitResponseBodyData) *FetchGitResponseBody {
	s.Data = v
	return s
}

func (s *FetchGitResponseBody) SetErrorCode(v string) *FetchGitResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *FetchGitResponseBody) SetErrorMessage(v string) *FetchGitResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *FetchGitResponseBody) SetHttpCode(v int32) *FetchGitResponseBody {
	s.HttpCode = &v
	return s
}

func (s *FetchGitResponseBody) SetRequestId(v string) *FetchGitResponseBody {
	s.RequestId = &v
	return s
}

func (s *FetchGitResponseBody) SetSuccess(v bool) *FetchGitResponseBody {
	s.Success = &v
	return s
}

func (s *FetchGitResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type FetchGitResponseBodyData struct {
	// Indicates whether the fetch operation is successful.
	FetchSuccess *bool `json:"fetchSuccess,omitempty" xml:"fetchSuccess,omitempty"`
	// The latest commit ID of the remote repository.
	//
	// example:
	//
	// a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8****
	LatestCommitId *string `json:"latestCommitId,omitempty" xml:"latestCommitId,omitempty"`
	// The message of the fetch operation.
	//
	// example:
	//
	// Current ticket status is EXECUTING, please wait
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Indicates whether the remote repository has updates.
	RemoteHasUpdated *bool `json:"remoteHasUpdated,omitempty" xml:"remoteHasUpdated,omitempty"`
}

func (s FetchGitResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s FetchGitResponseBodyData) GoString() string {
	return s.String()
}

func (s *FetchGitResponseBodyData) GetFetchSuccess() *bool {
	return s.FetchSuccess
}

func (s *FetchGitResponseBodyData) GetLatestCommitId() *string {
	return s.LatestCommitId
}

func (s *FetchGitResponseBodyData) GetMessage() *string {
	return s.Message
}

func (s *FetchGitResponseBodyData) GetRemoteHasUpdated() *bool {
	return s.RemoteHasUpdated
}

func (s *FetchGitResponseBodyData) SetFetchSuccess(v bool) *FetchGitResponseBodyData {
	s.FetchSuccess = &v
	return s
}

func (s *FetchGitResponseBodyData) SetLatestCommitId(v string) *FetchGitResponseBodyData {
	s.LatestCommitId = &v
	return s
}

func (s *FetchGitResponseBodyData) SetMessage(v string) *FetchGitResponseBodyData {
	s.Message = &v
	return s
}

func (s *FetchGitResponseBodyData) SetRemoteHasUpdated(v bool) *FetchGitResponseBodyData {
	s.RemoteHasUpdated = &v
	return s
}

func (s *FetchGitResponseBodyData) Validate() error {
	return dara.Validate(s)
}
