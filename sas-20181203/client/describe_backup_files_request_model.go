// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBackupFilesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v string) *DescribeBackupFilesRequest
	GetCurrentPage() *string
	SetPageSize(v string) *DescribeBackupFilesRequest
	GetPageSize() *string
	SetPath(v string) *DescribeBackupFilesRequest
	GetPath() *string
	SetResourceDirectoryAccountId(v int64) *DescribeBackupFilesRequest
	GetResourceDirectoryAccountId() *int64
	SetSnapshotHash(v string) *DescribeBackupFilesRequest
	GetSnapshotHash() *string
	SetUuid(v string) *DescribeBackupFilesRequest
	GetUuid() *string
}

type DescribeBackupFilesRequest struct {
	// The number of the page to return. Default value: **1**, which indicates that the first page is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *string `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The settings for the number of backup files to return on each page during paging in a paged query. Default value: **10**, which indicates that 10 backup files are returned on each page.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The path of the backup policy file.
	//
	// example:
	//
	// “”
	Path                       *string `json:"Path,omitempty" xml:"Path,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The hash value of the backup file version.
	//
	// > You can first call the [DescribeUserBackupMachines](~~DescribeUserBackupMachines~~) operation to obtain the server UUID, and then call the [DescribeSnapshots](~~DescribeSnapshots~~) operation to query snapshots. You can obtain this parameter from the Snapshots[].SnapshotHash field in the response.
	//
	// This parameter is required.
	//
	// example:
	//
	// a7f26223ef3974c6fac324cd37713ab65ab618859d20b4039192a5da44d77b63
	SnapshotHash *string `json:"SnapshotHash,omitempty" xml:"SnapshotHash,omitempty"`
	// The UUID of the server protected by the anti-ransomware policy.
	//
	// > You can call the [DescribeUserBackupMachines](~~DescribeUserBackupMachines~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 6d5b361f-958d-48a8-a9d2-d6e82c1a****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s DescribeBackupFilesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupFilesRequest) GoString() string {
	return s.String()
}

func (s *DescribeBackupFilesRequest) GetCurrentPage() *string {
	return s.CurrentPage
}

func (s *DescribeBackupFilesRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *DescribeBackupFilesRequest) GetPath() *string {
	return s.Path
}

func (s *DescribeBackupFilesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeBackupFilesRequest) GetSnapshotHash() *string {
	return s.SnapshotHash
}

func (s *DescribeBackupFilesRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DescribeBackupFilesRequest) SetCurrentPage(v string) *DescribeBackupFilesRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeBackupFilesRequest) SetPageSize(v string) *DescribeBackupFilesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeBackupFilesRequest) SetPath(v string) *DescribeBackupFilesRequest {
	s.Path = &v
	return s
}

func (s *DescribeBackupFilesRequest) SetResourceDirectoryAccountId(v int64) *DescribeBackupFilesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeBackupFilesRequest) SetSnapshotHash(v string) *DescribeBackupFilesRequest {
	s.SnapshotHash = &v
	return s
}

func (s *DescribeBackupFilesRequest) SetUuid(v string) *DescribeBackupFilesRequest {
	s.Uuid = &v
	return s
}

func (s *DescribeBackupFilesRequest) Validate() error {
	return dara.Validate(s)
}
