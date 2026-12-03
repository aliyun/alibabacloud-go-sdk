// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSqlFilesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*SqlFile) *ListSqlFilesResponseBody
	GetData() []*SqlFile
	SetErrorCode(v string) *ListSqlFilesResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *ListSqlFilesResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *ListSqlFilesResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListSqlFilesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListSqlFilesResponseBody
	GetSuccess() *bool
}

type ListSqlFilesResponseBody struct {
	// The list of query scripts.
	Data []*SqlFile `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The business error code. This field is not empty if success is false, and is empty if success is true.
	//
	// example:
	//
	// ""
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This field is not empty if success is false, and is empty if success is true.
	//
	// example:
	//
	// ""
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The business status code, which is always 200. Use the success field to determine whether the request is successful.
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
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ListSqlFilesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSqlFilesResponseBody) GoString() string {
	return s.String()
}

func (s *ListSqlFilesResponseBody) GetData() []*SqlFile {
	return s.Data
}

func (s *ListSqlFilesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListSqlFilesResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListSqlFilesResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListSqlFilesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSqlFilesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListSqlFilesResponseBody) SetData(v []*SqlFile) *ListSqlFilesResponseBody {
	s.Data = v
	return s
}

func (s *ListSqlFilesResponseBody) SetErrorCode(v string) *ListSqlFilesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListSqlFilesResponseBody) SetErrorMessage(v string) *ListSqlFilesResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *ListSqlFilesResponseBody) SetHttpCode(v int32) *ListSqlFilesResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListSqlFilesResponseBody) SetRequestId(v string) *ListSqlFilesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSqlFilesResponseBody) SetSuccess(v bool) *ListSqlFilesResponseBody {
	s.Success = &v
	return s
}

func (s *ListSqlFilesResponseBody) Validate() error {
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
