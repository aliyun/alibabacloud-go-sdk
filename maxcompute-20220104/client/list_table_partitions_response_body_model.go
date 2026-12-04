// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTablePartitionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListTablePartitionsResponseBodyData) *ListTablePartitionsResponseBody
	GetData() *ListTablePartitionsResponseBodyData
	SetRequestId(v string) *ListTablePartitionsResponseBody
	GetRequestId() *string
}

type ListTablePartitionsResponseBody struct {
	// The table partitions and pagination information for the current page.
	Data *ListTablePartitionsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The ID of the request. You can use this ID to query request logs and troubleshoot exceptions.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListTablePartitionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTablePartitionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListTablePartitionsResponseBody) GetData() *ListTablePartitionsResponseBodyData {
	return s.Data
}

func (s *ListTablePartitionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTablePartitionsResponseBody) SetData(v *ListTablePartitionsResponseBodyData) *ListTablePartitionsResponseBody {
	s.Data = v
	return s
}

func (s *ListTablePartitionsResponseBody) SetRequestId(v string) *ListTablePartitionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTablePartitionsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTablePartitionsResponseBodyData struct {
	// The pagination cursor for the next page. An empty value indicates that there are no more pages for the current query.
	//
	// example:
	//
	// example_next_marker
	Marker *string `json:"marker,omitempty" xml:"marker,omitempty"`
	// The number of entries returned on the current page.
	//
	// example:
	//
	// 10
	MaxItem *int32 `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
	// The list of partitions on the current page.
	Partitions []*ListTablePartitionsResponseBodyDataPartitions `json:"partitions,omitempty" xml:"partitions,omitempty" type:"Repeated"`
}

func (s ListTablePartitionsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListTablePartitionsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListTablePartitionsResponseBodyData) GetMarker() *string {
	return s.Marker
}

func (s *ListTablePartitionsResponseBodyData) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListTablePartitionsResponseBodyData) GetPartitions() []*ListTablePartitionsResponseBodyDataPartitions {
	return s.Partitions
}

func (s *ListTablePartitionsResponseBodyData) SetMarker(v string) *ListTablePartitionsResponseBodyData {
	s.Marker = &v
	return s
}

func (s *ListTablePartitionsResponseBodyData) SetMaxItem(v int32) *ListTablePartitionsResponseBodyData {
	s.MaxItem = &v
	return s
}

func (s *ListTablePartitionsResponseBodyData) SetPartitions(v []*ListTablePartitionsResponseBodyDataPartitions) *ListTablePartitionsResponseBodyData {
	s.Partitions = v
	return s
}

func (s *ListTablePartitionsResponseBodyData) Validate() error {
	if s.Partitions != nil {
		for _, item := range s.Partitions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTablePartitionsResponseBodyDataPartitions struct {
	// The creation time of the partition. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1793520000000
	CreationTime *int64 `json:"creationTime,omitempty" xml:"creationTime,omitempty"`
	// The last access time of the partition data. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1793520000000
	LastAccessTime *int64 `json:"lastAccessTime,omitempty" xml:"lastAccessTime,omitempty"`
	// The last modification time of the partition metadata. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1793520000000
	LastDDLTime *int64 `json:"lastDDLTime,omitempty" xml:"lastDDLTime,omitempty"`
	// The last modification time of the partition data. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1793520000000
	LastModifiedTime *int64 `json:"lastModifiedTime,omitempty" xml:"lastModifiedTime,omitempty"`
	// The partition specification.
	//
	// example:
	//
	// ds=20261101
	PartitionSpec *string `json:"partitionSpec,omitempty" xml:"partitionSpec,omitempty"`
	// The physical storage size of the partition, in bytes.
	//
	// example:
	//
	// 1024
	PhysicalSize *int64 `json:"physicalSize,omitempty" xml:"physicalSize,omitempty"`
	// The logical data size of the partition, in bytes.
	//
	// example:
	//
	// 1024
	Size *int64 `json:"size,omitempty" xml:"size,omitempty"`
}

func (s ListTablePartitionsResponseBodyDataPartitions) String() string {
	return dara.Prettify(s)
}

func (s ListTablePartitionsResponseBodyDataPartitions) GoString() string {
	return s.String()
}

func (s *ListTablePartitionsResponseBodyDataPartitions) GetCreationTime() *int64 {
	return s.CreationTime
}

func (s *ListTablePartitionsResponseBodyDataPartitions) GetLastAccessTime() *int64 {
	return s.LastAccessTime
}

func (s *ListTablePartitionsResponseBodyDataPartitions) GetLastDDLTime() *int64 {
	return s.LastDDLTime
}

func (s *ListTablePartitionsResponseBodyDataPartitions) GetLastModifiedTime() *int64 {
	return s.LastModifiedTime
}

func (s *ListTablePartitionsResponseBodyDataPartitions) GetPartitionSpec() *string {
	return s.PartitionSpec
}

func (s *ListTablePartitionsResponseBodyDataPartitions) GetPhysicalSize() *int64 {
	return s.PhysicalSize
}

func (s *ListTablePartitionsResponseBodyDataPartitions) GetSize() *int64 {
	return s.Size
}

func (s *ListTablePartitionsResponseBodyDataPartitions) SetCreationTime(v int64) *ListTablePartitionsResponseBodyDataPartitions {
	s.CreationTime = &v
	return s
}

func (s *ListTablePartitionsResponseBodyDataPartitions) SetLastAccessTime(v int64) *ListTablePartitionsResponseBodyDataPartitions {
	s.LastAccessTime = &v
	return s
}

func (s *ListTablePartitionsResponseBodyDataPartitions) SetLastDDLTime(v int64) *ListTablePartitionsResponseBodyDataPartitions {
	s.LastDDLTime = &v
	return s
}

func (s *ListTablePartitionsResponseBodyDataPartitions) SetLastModifiedTime(v int64) *ListTablePartitionsResponseBodyDataPartitions {
	s.LastModifiedTime = &v
	return s
}

func (s *ListTablePartitionsResponseBodyDataPartitions) SetPartitionSpec(v string) *ListTablePartitionsResponseBodyDataPartitions {
	s.PartitionSpec = &v
	return s
}

func (s *ListTablePartitionsResponseBodyDataPartitions) SetPhysicalSize(v int64) *ListTablePartitionsResponseBodyDataPartitions {
	s.PhysicalSize = &v
	return s
}

func (s *ListTablePartitionsResponseBodyDataPartitions) SetSize(v int64) *ListTablePartitionsResponseBodyDataPartitions {
	s.Size = &v
	return s
}

func (s *ListTablePartitionsResponseBodyDataPartitions) Validate() error {
	return dara.Validate(s)
}
