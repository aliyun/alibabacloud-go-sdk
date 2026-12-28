// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSuspEventQuaraFilesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v string) *DescribeSuspEventQuaraFilesRequest
	GetCurrentPage() *string
	SetFrom(v string) *DescribeSuspEventQuaraFilesRequest
	GetFrom() *string
	SetGroupId(v string) *DescribeSuspEventQuaraFilesRequest
	GetGroupId() *string
	SetGroupingId(v int64) *DescribeSuspEventQuaraFilesRequest
	GetGroupingId() *int64
	SetPageSize(v string) *DescribeSuspEventQuaraFilesRequest
	GetPageSize() *string
	SetQuaraTag(v string) *DescribeSuspEventQuaraFilesRequest
	GetQuaraTag() *string
	SetResourceDirectoryAccountId(v int64) *DescribeSuspEventQuaraFilesRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeSuspEventQuaraFilesRequest
	GetSourceIp() *string
	SetStatus(v string) *DescribeSuspEventQuaraFilesRequest
	GetStatus() *string
}

type DescribeSuspEventQuaraFilesRequest struct {
	// The page number of the file list to return.
	//
	// example:
	//
	// 1
	CurrentPage *string `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The source identifier of the request. Set the value to **sas**.
	//
	// example:
	//
	// sas
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// Deprecated
	//
	// The ID of the asset group.
	//
	// example:
	//
	// 10541428
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The ID of the server group to which the quarantined file belongs.
	//
	// example:
	//
	// 11472451
	GroupingId *int64 `json:"GroupingId,omitempty" xml:"GroupingId,omitempty"`
	// The maximum number of entries to return on each page during paging for a paged query.
	//
	// example:
	//
	// 20
	PageSize *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The unique identifier of the quarantined file.
	//
	// example:
	//
	// a31337789f64d39b2219733ec99f9af7
	QuaraTag *string `json:"QuaraTag,omitempty" xml:"QuaraTag,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The IP address of the access source.
	//
	// example:
	//
	// 59.82.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The status of the quarantined files to query. Valid values:
	//
	// - **quaraFailed**: Quarantine failed.
	//
	// - **quaraDone**: Quarantine succeeded.
	//
	// - **quaraing**: Quarantining.
	//
	// - **rollbackFailed**: Restoration failed.
	//
	// - **rollbackDone**: Restoration succeeded.
	//
	// - **rollbacking**: Restoring.
	//
	// example:
	//
	// quaraDone
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeSuspEventQuaraFilesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSuspEventQuaraFilesRequest) GoString() string {
	return s.String()
}

func (s *DescribeSuspEventQuaraFilesRequest) GetCurrentPage() *string {
	return s.CurrentPage
}

func (s *DescribeSuspEventQuaraFilesRequest) GetFrom() *string {
	return s.From
}

func (s *DescribeSuspEventQuaraFilesRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *DescribeSuspEventQuaraFilesRequest) GetGroupingId() *int64 {
	return s.GroupingId
}

func (s *DescribeSuspEventQuaraFilesRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *DescribeSuspEventQuaraFilesRequest) GetQuaraTag() *string {
	return s.QuaraTag
}

func (s *DescribeSuspEventQuaraFilesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSuspEventQuaraFilesRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeSuspEventQuaraFilesRequest) GetStatus() *string {
	return s.Status
}

func (s *DescribeSuspEventQuaraFilesRequest) SetCurrentPage(v string) *DescribeSuspEventQuaraFilesRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeSuspEventQuaraFilesRequest) SetFrom(v string) *DescribeSuspEventQuaraFilesRequest {
	s.From = &v
	return s
}

func (s *DescribeSuspEventQuaraFilesRequest) SetGroupId(v string) *DescribeSuspEventQuaraFilesRequest {
	s.GroupId = &v
	return s
}

func (s *DescribeSuspEventQuaraFilesRequest) SetGroupingId(v int64) *DescribeSuspEventQuaraFilesRequest {
	s.GroupingId = &v
	return s
}

func (s *DescribeSuspEventQuaraFilesRequest) SetPageSize(v string) *DescribeSuspEventQuaraFilesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeSuspEventQuaraFilesRequest) SetQuaraTag(v string) *DescribeSuspEventQuaraFilesRequest {
	s.QuaraTag = &v
	return s
}

func (s *DescribeSuspEventQuaraFilesRequest) SetResourceDirectoryAccountId(v int64) *DescribeSuspEventQuaraFilesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSuspEventQuaraFilesRequest) SetSourceIp(v string) *DescribeSuspEventQuaraFilesRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeSuspEventQuaraFilesRequest) SetStatus(v string) *DescribeSuspEventQuaraFilesRequest {
	s.Status = &v
	return s
}

func (s *DescribeSuspEventQuaraFilesRequest) Validate() error {
	return dara.Validate(s)
}
