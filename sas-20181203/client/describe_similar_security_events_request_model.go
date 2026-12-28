// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSimilarSecurityEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeSimilarSecurityEventsRequest
	GetCurrentPage() *int32
	SetLang(v string) *DescribeSimilarSecurityEventsRequest
	GetLang() *string
	SetPageSize(v int32) *DescribeSimilarSecurityEventsRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeSimilarSecurityEventsRequest
	GetResourceDirectoryAccountId() *int64
	SetResourceOwnerId(v int64) *DescribeSimilarSecurityEventsRequest
	GetResourceOwnerId() *int64
	SetSourceIp(v string) *DescribeSimilarSecurityEventsRequest
	GetSourceIp() *string
	SetTaskId(v int64) *DescribeSimilarSecurityEventsRequest
	GetTaskId() *int64
}

type DescribeSimilarSecurityEventsRequest struct {
	// Specifies the page number of the returned results. Default value: **1**, which indicates that the first page is returned.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The number of alert events to return on each page. Default value: **20**, which indicates that 20 alert events are returned on each page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	ResourceOwnerId            *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The IP address of the access source.
	//
	// example:
	//
	// 1.2.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The ID of the query task. You can call the [CreateSimilarSecurityEventsQueryTask](~~CreateSimilarSecurityEventsQueryTask~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1689135
	TaskId *int64 `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DescribeSimilarSecurityEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSimilarSecurityEventsRequest) GoString() string {
	return s.String()
}

func (s *DescribeSimilarSecurityEventsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeSimilarSecurityEventsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeSimilarSecurityEventsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeSimilarSecurityEventsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSimilarSecurityEventsRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeSimilarSecurityEventsRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeSimilarSecurityEventsRequest) GetTaskId() *int64 {
	return s.TaskId
}

func (s *DescribeSimilarSecurityEventsRequest) SetCurrentPage(v int32) *DescribeSimilarSecurityEventsRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeSimilarSecurityEventsRequest) SetLang(v string) *DescribeSimilarSecurityEventsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeSimilarSecurityEventsRequest) SetPageSize(v int32) *DescribeSimilarSecurityEventsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeSimilarSecurityEventsRequest) SetResourceDirectoryAccountId(v int64) *DescribeSimilarSecurityEventsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSimilarSecurityEventsRequest) SetResourceOwnerId(v int64) *DescribeSimilarSecurityEventsRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeSimilarSecurityEventsRequest) SetSourceIp(v string) *DescribeSimilarSecurityEventsRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeSimilarSecurityEventsRequest) SetTaskId(v int64) *DescribeSimilarSecurityEventsRequest {
	s.TaskId = &v
	return s
}

func (s *DescribeSimilarSecurityEventsRequest) Validate() error {
	return dara.Validate(s)
}
