// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshPartitionStorageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPartitionName(v string) *RefreshPartitionStorageRequest
	GetPartitionName() *string
}

type RefreshPartitionStorageRequest struct {
	// 要核查的一个分区名，例如 dt=2026-12-01/hour=09。
	//
	// This parameter is required.
	//
	// example:
	//
	// dt=2026-12-01/hr=10
	PartitionName *string `json:"partitionName,omitempty" xml:"partitionName,omitempty"`
}

func (s RefreshPartitionStorageRequest) String() string {
	return dara.Prettify(s)
}

func (s RefreshPartitionStorageRequest) GoString() string {
	return s.String()
}

func (s *RefreshPartitionStorageRequest) GetPartitionName() *string {
	return s.PartitionName
}

func (s *RefreshPartitionStorageRequest) SetPartitionName(v string) *RefreshPartitionStorageRequest {
	s.PartitionName = &v
	return s
}

func (s *RefreshPartitionStorageRequest) Validate() error {
	return dara.Validate(s)
}
