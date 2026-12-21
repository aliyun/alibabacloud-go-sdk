// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOssObjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListOssObjectResponseBody
	GetCode() *string
	SetFileCount(v int64) *ListOssObjectResponseBody
	GetFileCount() *int64
	SetHttpStatusCode(v int32) *ListOssObjectResponseBody
	GetHttpStatusCode() *int32
	SetLimitExceeded(v bool) *ListOssObjectResponseBody
	GetLimitExceeded() *bool
	SetMessage(v string) *ListOssObjectResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListOssObjectResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListOssObjectResponseBody
	GetSuccess() *bool
}

type ListOssObjectResponseBody struct {
	// The return code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The exact number of files in the directory when LimitExceeded is false. Returns 0 for an empty directory. When LimitExceeded is true, returns the limit plus 1, indicating that there are at least this many files.
	//
	// example:
	//
	// 12
	FileCount *int64 `json:"FileCount,omitempty" xml:"FileCount,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// Indicates whether the file count exceeds the limit for C2PA batch signing tasks. The value is false when the count exactly reaches the limit. The service immediately returns true after finding the first file that exceeds the limit.
	//
	// example:
	//
	// false
	LimitExceeded *bool `json:"LimitExceeded,omitempty" xml:"LimitExceeded,omitempty"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 01A03DCE-4091-1A91-9810-692C3D783877
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListOssObjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListOssObjectResponseBody) GoString() string {
	return s.String()
}

func (s *ListOssObjectResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListOssObjectResponseBody) GetFileCount() *int64 {
	return s.FileCount
}

func (s *ListOssObjectResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListOssObjectResponseBody) GetLimitExceeded() *bool {
	return s.LimitExceeded
}

func (s *ListOssObjectResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListOssObjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListOssObjectResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListOssObjectResponseBody) SetCode(v string) *ListOssObjectResponseBody {
	s.Code = &v
	return s
}

func (s *ListOssObjectResponseBody) SetFileCount(v int64) *ListOssObjectResponseBody {
	s.FileCount = &v
	return s
}

func (s *ListOssObjectResponseBody) SetHttpStatusCode(v int32) *ListOssObjectResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListOssObjectResponseBody) SetLimitExceeded(v bool) *ListOssObjectResponseBody {
	s.LimitExceeded = &v
	return s
}

func (s *ListOssObjectResponseBody) SetMessage(v string) *ListOssObjectResponseBody {
	s.Message = &v
	return s
}

func (s *ListOssObjectResponseBody) SetRequestId(v string) *ListOssObjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListOssObjectResponseBody) SetSuccess(v bool) *ListOssObjectResponseBody {
	s.Success = &v
	return s
}

func (s *ListOssObjectResponseBody) Validate() error {
	return dara.Validate(s)
}
