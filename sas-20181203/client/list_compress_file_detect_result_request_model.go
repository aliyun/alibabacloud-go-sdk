// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCompressFileDetectResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListCompressFileDetectResultRequest
	GetCurrentPage() *int32
	SetHashKey(v string) *ListCompressFileDetectResultRequest
	GetHashKey() *string
	SetPageSize(v int32) *ListCompressFileDetectResultRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListCompressFileDetectResultRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *ListCompressFileDetectResultRequest
	GetSourceIp() *string
}

type ListCompressFileDetectResultRequest struct {
	// The page number of the current page returned for a paging query. Default value: 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The unique identifier of the file. This parameter is actually required. If it is not provided, the API returns a ServerError (500) error. The value must be the MD5 or SHA-256 hash of the file.
	//
	// example:
	//
	// 0a212417e65c26ff133cfff28f6c****
	HashKey *string `json:"HashKey,omitempty" xml:"HashKey,omitempty"`
	// The maximum number of entries returned per page for a paging query. Default value: 20.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize                   *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address of the request.
	//
	// example:
	//
	// 27.9.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s ListCompressFileDetectResultRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCompressFileDetectResultRequest) GoString() string {
	return s.String()
}

func (s *ListCompressFileDetectResultRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListCompressFileDetectResultRequest) GetHashKey() *string {
	return s.HashKey
}

func (s *ListCompressFileDetectResultRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCompressFileDetectResultRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListCompressFileDetectResultRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *ListCompressFileDetectResultRequest) SetCurrentPage(v int32) *ListCompressFileDetectResultRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListCompressFileDetectResultRequest) SetHashKey(v string) *ListCompressFileDetectResultRequest {
	s.HashKey = &v
	return s
}

func (s *ListCompressFileDetectResultRequest) SetPageSize(v int32) *ListCompressFileDetectResultRequest {
	s.PageSize = &v
	return s
}

func (s *ListCompressFileDetectResultRequest) SetResourceDirectoryAccountId(v int64) *ListCompressFileDetectResultRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListCompressFileDetectResultRequest) SetSourceIp(v string) *ListCompressFileDetectResultRequest {
	s.SourceIp = &v
	return s
}

func (s *ListCompressFileDetectResultRequest) Validate() error {
	return dara.Validate(s)
}
