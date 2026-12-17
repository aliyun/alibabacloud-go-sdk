// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQuerySnapshotJobListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndOfJobCreatedTimeRange(v string) *QuerySnapshotJobListRequest
	GetEndOfJobCreatedTimeRange() *string
	SetMaximumPageSize(v int64) *QuerySnapshotJobListRequest
	GetMaximumPageSize() *int64
	SetNextPageToken(v string) *QuerySnapshotJobListRequest
	GetNextPageToken() *string
	SetOwnerAccount(v string) *QuerySnapshotJobListRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *QuerySnapshotJobListRequest
	GetOwnerId() *int64
	SetPipelineId(v string) *QuerySnapshotJobListRequest
	GetPipelineId() *string
	SetResourceOwnerAccount(v string) *QuerySnapshotJobListRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *QuerySnapshotJobListRequest
	GetResourceOwnerId() *int64
	SetSnapshotJobIds(v string) *QuerySnapshotJobListRequest
	GetSnapshotJobIds() *string
	SetStartOfJobCreatedTimeRange(v string) *QuerySnapshotJobListRequest
	GetStartOfJobCreatedTimeRange() *string
	SetState(v string) *QuerySnapshotJobListRequest
	GetState() *string
}

type QuerySnapshotJobListRequest struct {
	// The latest time when the snapshot job was created.
	//
	// - Specify the time in the ISO 8601 standard. The time must be in UTC.
	//
	// - Format: YYYY-MM-DDThh:mm:ssZ.
	//
	// example:
	//
	// 2014-01-12T12:00:00Z
	EndOfJobCreatedTimeRange *string `json:"EndOfJobCreatedTimeRange,omitempty" xml:"EndOfJobCreatedTimeRange,omitempty"`
	// The maximum number of entries to return on each page in a paging query.
	//
	// - Valid values: **[1,300\]**.
	//
	// - Default value: **30**.
	//
	// example:
	//
	// 30
	MaximumPageSize *int64 `json:"MaximumPageSize,omitempty" xml:"MaximumPageSize,omitempty"`
	// The token for the next page, which is a 32-character UUID.
	//
	// - If the query results exceed one page, the NextPageToken parameter is returned and updated for each query. Use the returned token in the next query.
	//
	// example:
	//
	// cc6cbef8e8d5481ca536f5d2a466****
	NextPageToken *string `json:"NextPageToken,omitempty" xml:"NextPageToken,omitempty"`
	OwnerAccount  *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId       *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The ID of the MPS queue. For more information, see [Terms](https://help.aliyun.com/document_detail/29197.html).
	//
	// - Valid values: You can query and create MPS queues from the [MPS console](https://mps.console.aliyun.com/overview) by choosing **Global Settings*	- > **Pipelines**.
	//
	// - If you require asynchronous notifications, bind an MNS message to the MPS queue. For more information, see <props="china">[Receive message notifications](https://help.aliyun.com/document_detail/42618.html)<props="intl">[Receive message notifications](https://www.alibabacloud.com/help/zh/apsaravideo-for-media-processing/latest/receive-message-notifications).
	//
	// example:
	//
	// b11c171cced04565b1f38f1ecc39****
	PipelineId           *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The list of snapshot job IDs.
	//
	// - You can query up to **10*	- snapshot jobs at a time. Separate multiple IDs with commas (,).
	//
	// - You can obtain the IDs from the [MPS console](https://mps.console.aliyun.com/overview) by choosing **Job Management*	- > **Snapshots**, or from the response parameters of the [Submit a snapshot job](https://help.aliyun.com/document_detail/602857.html) operation.
	//
	// example:
	//
	// 72dfa5e679ab4be9a3ed9974c736****
	SnapshotJobIds *string `json:"SnapshotJobIds,omitempty" xml:"SnapshotJobIds,omitempty"`
	// The earliest time when the snapshot job was created.
	//
	// - Specify the time in the ISO 8601 standard. The time must be in UTC.
	//
	// - Format: YYYY-MM-DDThh:mm:ssZ.
	//
	// example:
	//
	// 2014-01-10T12:00:00Z
	StartOfJobCreatedTimeRange *string `json:"StartOfJobCreatedTimeRange,omitempty" xml:"StartOfJobCreatedTimeRange,omitempty"`
	// The snapshot status to query. Valid values:
	//
	// - **Submitted**: submitted
	//
	// - **Snapshoting**: in progress
	//
	// - **Success**: successful
	//
	// - **Fail**: failed
	//
	// example:
	//
	// Snapshoting
	State *string `json:"State,omitempty" xml:"State,omitempty"`
}

func (s QuerySnapshotJobListRequest) String() string {
	return dara.Prettify(s)
}

func (s QuerySnapshotJobListRequest) GoString() string {
	return s.String()
}

func (s *QuerySnapshotJobListRequest) GetEndOfJobCreatedTimeRange() *string {
	return s.EndOfJobCreatedTimeRange
}

func (s *QuerySnapshotJobListRequest) GetMaximumPageSize() *int64 {
	return s.MaximumPageSize
}

func (s *QuerySnapshotJobListRequest) GetNextPageToken() *string {
	return s.NextPageToken
}

func (s *QuerySnapshotJobListRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *QuerySnapshotJobListRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *QuerySnapshotJobListRequest) GetPipelineId() *string {
	return s.PipelineId
}

func (s *QuerySnapshotJobListRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *QuerySnapshotJobListRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *QuerySnapshotJobListRequest) GetSnapshotJobIds() *string {
	return s.SnapshotJobIds
}

func (s *QuerySnapshotJobListRequest) GetStartOfJobCreatedTimeRange() *string {
	return s.StartOfJobCreatedTimeRange
}

func (s *QuerySnapshotJobListRequest) GetState() *string {
	return s.State
}

func (s *QuerySnapshotJobListRequest) SetEndOfJobCreatedTimeRange(v string) *QuerySnapshotJobListRequest {
	s.EndOfJobCreatedTimeRange = &v
	return s
}

func (s *QuerySnapshotJobListRequest) SetMaximumPageSize(v int64) *QuerySnapshotJobListRequest {
	s.MaximumPageSize = &v
	return s
}

func (s *QuerySnapshotJobListRequest) SetNextPageToken(v string) *QuerySnapshotJobListRequest {
	s.NextPageToken = &v
	return s
}

func (s *QuerySnapshotJobListRequest) SetOwnerAccount(v string) *QuerySnapshotJobListRequest {
	s.OwnerAccount = &v
	return s
}

func (s *QuerySnapshotJobListRequest) SetOwnerId(v int64) *QuerySnapshotJobListRequest {
	s.OwnerId = &v
	return s
}

func (s *QuerySnapshotJobListRequest) SetPipelineId(v string) *QuerySnapshotJobListRequest {
	s.PipelineId = &v
	return s
}

func (s *QuerySnapshotJobListRequest) SetResourceOwnerAccount(v string) *QuerySnapshotJobListRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *QuerySnapshotJobListRequest) SetResourceOwnerId(v int64) *QuerySnapshotJobListRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *QuerySnapshotJobListRequest) SetSnapshotJobIds(v string) *QuerySnapshotJobListRequest {
	s.SnapshotJobIds = &v
	return s
}

func (s *QuerySnapshotJobListRequest) SetStartOfJobCreatedTimeRange(v string) *QuerySnapshotJobListRequest {
	s.StartOfJobCreatedTimeRange = &v
	return s
}

func (s *QuerySnapshotJobListRequest) SetState(v string) *QuerySnapshotJobListRequest {
	s.State = &v
	return s
}

func (s *QuerySnapshotJobListRequest) Validate() error {
	return dara.Validate(s)
}
