// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitRepositoryLogResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetLogContent(v string) *GetGitRepositoryLogResponseBody
	GetLogContent() *string
	SetNextOffset(v int64) *GetGitRepositoryLogResponseBody
	GetNextOffset() *int64
	SetRequestId(v string) *GetGitRepositoryLogResponseBody
	GetRequestId() *string
	SetTotalLength(v int64) *GetGitRepositoryLogResponseBody
	GetTotalLength() *int64
}

type GetGitRepositoryLogResponseBody struct {
	// The log text segment.
	//
	// example:
	//
	// example
	LogContent *string `json:"LogContent,omitempty" xml:"LogContent,omitempty"`
	// The byte offset for the next read.
	//
	// example:
	//
	// 1
	NextOffset *int64 `json:"NextOffset,omitempty" xml:"NextOffset,omitempty"`
	// The request ID.
	//
	// example:
	//
	// request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of bytes of the current log.
	//
	// example:
	//
	// 1
	TotalLength *int64 `json:"TotalLength,omitempty" xml:"TotalLength,omitempty"`
}

func (s GetGitRepositoryLogResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetGitRepositoryLogResponseBody) GoString() string {
	return s.String()
}

func (s *GetGitRepositoryLogResponseBody) GetLogContent() *string {
	return s.LogContent
}

func (s *GetGitRepositoryLogResponseBody) GetNextOffset() *int64 {
	return s.NextOffset
}

func (s *GetGitRepositoryLogResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetGitRepositoryLogResponseBody) GetTotalLength() *int64 {
	return s.TotalLength
}

func (s *GetGitRepositoryLogResponseBody) SetLogContent(v string) *GetGitRepositoryLogResponseBody {
	s.LogContent = &v
	return s
}

func (s *GetGitRepositoryLogResponseBody) SetNextOffset(v int64) *GetGitRepositoryLogResponseBody {
	s.NextOffset = &v
	return s
}

func (s *GetGitRepositoryLogResponseBody) SetRequestId(v string) *GetGitRepositoryLogResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetGitRepositoryLogResponseBody) SetTotalLength(v int64) *GetGitRepositoryLogResponseBody {
	s.TotalLength = &v
	return s
}

func (s *GetGitRepositoryLogResponseBody) Validate() error {
	return dara.Validate(s)
}
