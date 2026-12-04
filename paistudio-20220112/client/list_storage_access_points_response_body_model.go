// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListStorageAccessPointsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessPoints(v []*ListStorageAccessPointsResponseBodyAccessPoints) *ListStorageAccessPointsResponseBody
	GetAccessPoints() []*ListStorageAccessPointsResponseBodyAccessPoints
	SetPageNumber(v int32) *ListStorageAccessPointsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListStorageAccessPointsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListStorageAccessPointsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListStorageAccessPointsResponseBody
	GetTotalCount() *int32
}

type ListStorageAccessPointsResponseBody struct {
	// The access point options for the specified role in the target file system.
	//
	// This parameter is required.
	AccessPoints []*ListStorageAccessPointsResponseBodyAccessPoints `json:"AccessPoints,omitempty" xml:"AccessPoints,omitempty" type:"Repeated"`
	// Always returns the actual page number used. If the page number exceeds the last page, the list is empty, but TotalCount still represents the total number of matched items.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// Always returns the actual page size used, which may be greater than the actual number of entries returned on the current page.
	//
	// example:
	//
	// 100
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The unique identifier of the request, which is used to locate and troubleshoot issues.
	//
	// This parameter is required.
	//
	// example:
	//
	// A323836B-5BC6-45A6-8048-60675C23D67E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of access points for which the role has mount permissions and that match the keyword.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListStorageAccessPointsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListStorageAccessPointsResponseBody) GoString() string {
	return s.String()
}

func (s *ListStorageAccessPointsResponseBody) GetAccessPoints() []*ListStorageAccessPointsResponseBodyAccessPoints {
	return s.AccessPoints
}

func (s *ListStorageAccessPointsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListStorageAccessPointsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListStorageAccessPointsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListStorageAccessPointsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListStorageAccessPointsResponseBody) SetAccessPoints(v []*ListStorageAccessPointsResponseBodyAccessPoints) *ListStorageAccessPointsResponseBody {
	s.AccessPoints = v
	return s
}

func (s *ListStorageAccessPointsResponseBody) SetPageNumber(v int32) *ListStorageAccessPointsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListStorageAccessPointsResponseBody) SetPageSize(v int32) *ListStorageAccessPointsResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListStorageAccessPointsResponseBody) SetRequestId(v string) *ListStorageAccessPointsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListStorageAccessPointsResponseBody) SetTotalCount(v int32) *ListStorageAccessPointsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListStorageAccessPointsResponseBody) Validate() error {
	if s.AccessPoints != nil {
		for _, item := range s.AccessPoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListStorageAccessPointsResponseBodyAccessPoints struct {
	// The ARN of the access point returned by NAS, which is the same as AccessPointArn.
	//
	// example:
	//
	// acs:nas:cn-hangzhou:1042612830144667:filesystem/bmcpfs-290tacda0jlotrqhssi:cpfsaccesspoint/ap-2hp2f5qo8qm4hhv5c
	ARN *string `json:"ARN,omitempty" xml:"ARN,omitempty"`
	// The full ARN of the access point.
	//
	// This parameter is required.
	//
	// example:
	//
	// acs:nas:cn-hangzhou:1042612830144667:filesystem/bmcpfs-290tacda0jlotrqhssi:cpfsaccesspoint/ap-2hp2f5qo8qm4hhv5c
	AccessPointArn *string `json:"AccessPointArn,omitempty" xml:"AccessPointArn,omitempty"`
	// The ID of the access point.
	//
	// This parameter is required.
	//
	// example:
	//
	// ap-2hp2f5qo8qm4hhv5c
	AccessPointId *string `json:"AccessPointId,omitempty" xml:"AccessPointId,omitempty"`
	// Indicates whether the role has write permissions for the access point. This write capability prompt is generated based on the RAM batch authentication result of the selected role and may come from a short-term cache. Actual write permissions must still be verified when a task is submitted.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	CanWrite *bool `json:"CanWrite,omitempty" xml:"CanWrite,omitempty"`
	// The time when the NAS resource was created. The value is a UTC ISO 8601 string.
	//
	// example:
	//
	// 2026-10-29T14:35:00Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the NAS access point, which is used as the display name of the access point.
	//
	// example:
	//
	// training-data
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The file system ID.
	//
	// example:
	//
	// bmcpfs-290tacda0jlotrqhssi
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	// The time when the NAS resource was modified. The value is a UTC ISO 8601 string.
	//
	// example:
	//
	// 2026-10-29T14:35:01Z
	ModifyTime *string `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The region to which the access point belongs.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The root directory information of the NAS access point.
	RootDirectory *ListStorageAccessPointsResponseBodyAccessPointsRootDirectory `json:"RootDirectory,omitempty" xml:"RootDirectory,omitempty" type:"Struct"`
	// The status of the NAS access point. The original value and case are preserved and are not changed based on CanWrite.
	//
	// example:
	//
	// Active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The list of NAS tags. The value can be null if NAS does not return tags.
	Tags []*ListStorageAccessPointsResponseBodyAccessPointsTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s ListStorageAccessPointsResponseBodyAccessPoints) String() string {
	return dara.Prettify(s)
}

func (s ListStorageAccessPointsResponseBodyAccessPoints) GoString() string {
	return s.String()
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) GetARN() *string {
	return s.ARN
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) GetAccessPointArn() *string {
	return s.AccessPointArn
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) GetAccessPointId() *string {
	return s.AccessPointId
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) GetCanWrite() *bool {
	return s.CanWrite
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) GetDescription() *string {
	return s.Description
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) GetModifyTime() *string {
	return s.ModifyTime
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) GetRegionId() *string {
	return s.RegionId
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) GetRootDirectory() *ListStorageAccessPointsResponseBodyAccessPointsRootDirectory {
	return s.RootDirectory
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) GetStatus() *string {
	return s.Status
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) GetTags() []*ListStorageAccessPointsResponseBodyAccessPointsTags {
	return s.Tags
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) SetARN(v string) *ListStorageAccessPointsResponseBodyAccessPoints {
	s.ARN = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) SetAccessPointArn(v string) *ListStorageAccessPointsResponseBodyAccessPoints {
	s.AccessPointArn = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) SetAccessPointId(v string) *ListStorageAccessPointsResponseBodyAccessPoints {
	s.AccessPointId = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) SetCanWrite(v bool) *ListStorageAccessPointsResponseBodyAccessPoints {
	s.CanWrite = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) SetCreateTime(v string) *ListStorageAccessPointsResponseBodyAccessPoints {
	s.CreateTime = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) SetDescription(v string) *ListStorageAccessPointsResponseBodyAccessPoints {
	s.Description = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) SetFileSystemId(v string) *ListStorageAccessPointsResponseBodyAccessPoints {
	s.FileSystemId = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) SetModifyTime(v string) *ListStorageAccessPointsResponseBodyAccessPoints {
	s.ModifyTime = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) SetRegionId(v string) *ListStorageAccessPointsResponseBodyAccessPoints {
	s.RegionId = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) SetRootDirectory(v *ListStorageAccessPointsResponseBodyAccessPointsRootDirectory) *ListStorageAccessPointsResponseBodyAccessPoints {
	s.RootDirectory = v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) SetStatus(v string) *ListStorageAccessPointsResponseBodyAccessPoints {
	s.Status = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) SetTags(v []*ListStorageAccessPointsResponseBodyAccessPointsTags) *ListStorageAccessPointsResponseBodyAccessPoints {
	s.Tags = v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPoints) Validate() error {
	if s.RootDirectory != nil {
		if err := s.RootDirectory.Validate(); err != nil {
			return err
		}
	}
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListStorageAccessPointsResponseBodyAccessPointsRootDirectory struct {
	// The path of the root directory.
	//
	// example:
	//
	// /data
	RootPath *string `json:"RootPath,omitempty" xml:"RootPath,omitempty"`
	// The status of the root directory. The original NAS value is preserved.
	//
	// example:
	//
	// Ready
	RootPathStatus *string `json:"RootPathStatus,omitempty" xml:"RootPathStatus,omitempty"`
}

func (s ListStorageAccessPointsResponseBodyAccessPointsRootDirectory) String() string {
	return dara.Prettify(s)
}

func (s ListStorageAccessPointsResponseBodyAccessPointsRootDirectory) GoString() string {
	return s.String()
}

func (s *ListStorageAccessPointsResponseBodyAccessPointsRootDirectory) GetRootPath() *string {
	return s.RootPath
}

func (s *ListStorageAccessPointsResponseBodyAccessPointsRootDirectory) GetRootPathStatus() *string {
	return s.RootPathStatus
}

func (s *ListStorageAccessPointsResponseBodyAccessPointsRootDirectory) SetRootPath(v string) *ListStorageAccessPointsResponseBodyAccessPointsRootDirectory {
	s.RootPath = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPointsRootDirectory) SetRootPathStatus(v string) *ListStorageAccessPointsResponseBodyAccessPointsRootDirectory {
	s.RootPathStatus = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPointsRootDirectory) Validate() error {
	return dara.Validate(s)
}

type ListStorageAccessPointsResponseBodyAccessPointsTags struct {
	// The key of the tag.
	//
	// example:
	//
	// team
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The value of the tag.
	//
	// example:
	//
	// ml
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListStorageAccessPointsResponseBodyAccessPointsTags) String() string {
	return dara.Prettify(s)
}

func (s ListStorageAccessPointsResponseBodyAccessPointsTags) GoString() string {
	return s.String()
}

func (s *ListStorageAccessPointsResponseBodyAccessPointsTags) GetKey() *string {
	return s.Key
}

func (s *ListStorageAccessPointsResponseBodyAccessPointsTags) GetValue() *string {
	return s.Value
}

func (s *ListStorageAccessPointsResponseBodyAccessPointsTags) SetKey(v string) *ListStorageAccessPointsResponseBodyAccessPointsTags {
	s.Key = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPointsTags) SetValue(v string) *ListStorageAccessPointsResponseBodyAccessPointsTags {
	s.Value = &v
	return s
}

func (s *ListStorageAccessPointsResponseBodyAccessPointsTags) Validate() error {
	return dara.Validate(s)
}
