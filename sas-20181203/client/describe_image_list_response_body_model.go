// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetImageList(v []*DescribeImageListResponseBodyImageList) *DescribeImageListResponseBody
	GetImageList() []*DescribeImageListResponseBodyImageList
	SetPageInfo(v *DescribeImageListResponseBodyPageInfo) *DescribeImageListResponseBody
	GetPageInfo() *DescribeImageListResponseBodyPageInfo
	SetRequestId(v string) *DescribeImageListResponseBody
	GetRequestId() *string
}

type DescribeImageListResponseBody struct {
	// The list of image assets. Each item represents an image record.
	ImageList []*DescribeImageListResponseBodyImageList `json:"ImageList,omitempty" xml:"ImageList,omitempty" type:"Repeated"`
	// The pagination information.
	PageInfo *DescribeImageListResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// BC3B0DAE-CC0E-59E9-9383-6F060F22****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeImageListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageListResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeImageListResponseBody) GetImageList() []*DescribeImageListResponseBodyImageList {
	return s.ImageList
}

func (s *DescribeImageListResponseBody) GetPageInfo() *DescribeImageListResponseBodyPageInfo {
	return s.PageInfo
}

func (s *DescribeImageListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeImageListResponseBody) SetImageList(v []*DescribeImageListResponseBodyImageList) *DescribeImageListResponseBody {
	s.ImageList = v
	return s
}

func (s *DescribeImageListResponseBody) SetPageInfo(v *DescribeImageListResponseBodyPageInfo) *DescribeImageListResponseBody {
	s.PageInfo = v
	return s
}

func (s *DescribeImageListResponseBody) SetRequestId(v string) *DescribeImageListResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeImageListResponseBody) Validate() error {
	if s.ImageList != nil {
		for _, item := range s.ImageList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeImageListResponseBodyImageList struct {
	// The number of alerts for the image.
	//
	// example:
	//
	// 10
	AlarmCount *int32 `json:"AlarmCount,omitempty" xml:"AlarmCount,omitempty"`
	// The alert status of the image. Valid values:
	//
	// - **YES**: Alerts exist.
	//
	// - **NO**: No alerts exist.
	//
	// example:
	//
	// YES
	AlarmStatus *string `json:"AlarmStatus,omitempty" xml:"AlarmStatus,omitempty"`
	// The SHA-256 value of the image digest.
	//
	// example:
	//
	// a3521b04dfdd1361a24be6263f2983cf12ba910989f4d9f7324da7e1e89f****
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// The network access endpoint information of the Container Registry Enterprise Edition instance. This parameter is empty for instances other than Container Registry Enterprise Edition.
	//
	// example:
	//
	// cn-hangzhou-x7
	Endpoints *string `json:"Endpoints,omitempty" xml:"Endpoints,omitempty"`
	// The time when the image was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1636962328000
	ImageCreate *int64 `json:"ImageCreate,omitempty" xml:"ImageCreate,omitempty"`
	// The ID of the image returned by the image repository service. If the ID cannot be obtained, the value is unknown.
	//
	// example:
	//
	// bb0175afea16138815a8900adeeb0315d88a83a2376eeffa14db1d693a15****
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The size of the image. The value is the original size returned by the image repository service without unit conversion. If the size cannot be obtained, the value is 0.
	//
	// example:
	//
	// 157408623
	ImageSize *int64 `json:"ImageSize,omitempty" xml:"ImageSize,omitempty"`
	// The time when the image was updated. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1636974116000
	ImageUpdate *int64 `json:"ImageUpdate,omitempty" xml:"ImageUpdate,omitempty"`
	// Instance ID of the instance to which the image belongs. For Container Registry, this is instance ID of the Container Registry Enterprise Edition or Default Edition instance. For third-party registries, this is instance ID of the configuration record for the third-party private image repository.
	//
	// example:
	//
	// cri-a595qp31knh9****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region ID of the image instance.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The name of the image repository.
	//
	// example:
	//
	// opa-test
	RepoName *string `json:"RepoName,omitempty" xml:"RepoName,omitempty"`
	// The namespace of the image repository.
	//
	// example:
	//
	// libssh2
	RepoNamespace *string `json:"RepoNamespace,omitempty" xml:"RepoNamespace,omitempty"`
	// The type of the image repository. Valid values:
	//
	// - **PRIVATE**: Private repository.
	//
	// - **PUBLIC**: Public repository.
	//
	// example:
	//
	// PRIVATE
	RepoType *string `json:"RepoType,omitempty" xml:"RepoType,omitempty"`
	// The risk status of the image. Valid values:
	//
	// - **YES**: Risks exist.
	//
	// - **NO**: No risks exist.
	//
	// example:
	//
	// YES
	RiskStatus *string `json:"RiskStatus,omitempty" xml:"RiskStatus,omitempty"`
	// The status of the image returned by the image repository service, such as NORMAL.
	//
	// example:
	//
	// NORMAL
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The tag of the image.
	//
	// example:
	//
	// v1
	Tag *string `json:"Tag,omitempty" xml:"Tag,omitempty"`
	// The unique identifier of the image. The value is a 32-character hexadecimal string generated by using the MD5 algorithm to hash the regionId, instanceId, repoId, tag, and digest parameters.
	//
	// example:
	//
	// f58681174f944623345379e23b7b****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
	// The number of vulnerabilities in the image.
	//
	// example:
	//
	// 1
	VulCount *int32 `json:"VulCount,omitempty" xml:"VulCount,omitempty"`
	// The vulnerability status of the image. Valid values:
	//
	// - **YES**: Vulnerabilities exist.
	//
	// - **NO**: No vulnerabilities exist.
	//
	// example:
	//
	// YES
	VulStatus *string `json:"VulStatus,omitempty" xml:"VulStatus,omitempty"`
}

func (s DescribeImageListResponseBodyImageList) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageListResponseBodyImageList) GoString() string {
	return s.String()
}

func (s *DescribeImageListResponseBodyImageList) GetAlarmCount() *int32 {
	return s.AlarmCount
}

func (s *DescribeImageListResponseBodyImageList) GetAlarmStatus() *string {
	return s.AlarmStatus
}

func (s *DescribeImageListResponseBodyImageList) GetDigest() *string {
	return s.Digest
}

func (s *DescribeImageListResponseBodyImageList) GetEndpoints() *string {
	return s.Endpoints
}

func (s *DescribeImageListResponseBodyImageList) GetImageCreate() *int64 {
	return s.ImageCreate
}

func (s *DescribeImageListResponseBodyImageList) GetImageId() *string {
	return s.ImageId
}

func (s *DescribeImageListResponseBodyImageList) GetImageSize() *int64 {
	return s.ImageSize
}

func (s *DescribeImageListResponseBodyImageList) GetImageUpdate() *int64 {
	return s.ImageUpdate
}

func (s *DescribeImageListResponseBodyImageList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeImageListResponseBodyImageList) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeImageListResponseBodyImageList) GetRepoName() *string {
	return s.RepoName
}

func (s *DescribeImageListResponseBodyImageList) GetRepoNamespace() *string {
	return s.RepoNamespace
}

func (s *DescribeImageListResponseBodyImageList) GetRepoType() *string {
	return s.RepoType
}

func (s *DescribeImageListResponseBodyImageList) GetRiskStatus() *string {
	return s.RiskStatus
}

func (s *DescribeImageListResponseBodyImageList) GetStatus() *string {
	return s.Status
}

func (s *DescribeImageListResponseBodyImageList) GetTag() *string {
	return s.Tag
}

func (s *DescribeImageListResponseBodyImageList) GetUuid() *string {
	return s.Uuid
}

func (s *DescribeImageListResponseBodyImageList) GetVulCount() *int32 {
	return s.VulCount
}

func (s *DescribeImageListResponseBodyImageList) GetVulStatus() *string {
	return s.VulStatus
}

func (s *DescribeImageListResponseBodyImageList) SetAlarmCount(v int32) *DescribeImageListResponseBodyImageList {
	s.AlarmCount = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetAlarmStatus(v string) *DescribeImageListResponseBodyImageList {
	s.AlarmStatus = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetDigest(v string) *DescribeImageListResponseBodyImageList {
	s.Digest = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetEndpoints(v string) *DescribeImageListResponseBodyImageList {
	s.Endpoints = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetImageCreate(v int64) *DescribeImageListResponseBodyImageList {
	s.ImageCreate = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetImageId(v string) *DescribeImageListResponseBodyImageList {
	s.ImageId = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetImageSize(v int64) *DescribeImageListResponseBodyImageList {
	s.ImageSize = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetImageUpdate(v int64) *DescribeImageListResponseBodyImageList {
	s.ImageUpdate = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetInstanceId(v string) *DescribeImageListResponseBodyImageList {
	s.InstanceId = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetRegionId(v string) *DescribeImageListResponseBodyImageList {
	s.RegionId = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetRepoName(v string) *DescribeImageListResponseBodyImageList {
	s.RepoName = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetRepoNamespace(v string) *DescribeImageListResponseBodyImageList {
	s.RepoNamespace = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetRepoType(v string) *DescribeImageListResponseBodyImageList {
	s.RepoType = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetRiskStatus(v string) *DescribeImageListResponseBodyImageList {
	s.RiskStatus = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetStatus(v string) *DescribeImageListResponseBodyImageList {
	s.Status = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetTag(v string) *DescribeImageListResponseBodyImageList {
	s.Tag = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetUuid(v string) *DescribeImageListResponseBodyImageList {
	s.Uuid = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetVulCount(v int32) *DescribeImageListResponseBodyImageList {
	s.VulCount = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) SetVulStatus(v string) *DescribeImageListResponseBodyImageList {
	s.VulStatus = &v
	return s
}

func (s *DescribeImageListResponseBodyImageList) Validate() error {
	return dara.Validate(s)
}

type DescribeImageListResponseBodyPageInfo struct {
	// The number of images returned on the current page.
	//
	// example:
	//
	// 0
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The page number of the current page. Pages start from 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of entries returned per page. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of images that meet the query conditions.
	//
	// example:
	//
	// 0
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeImageListResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageListResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *DescribeImageListResponseBodyPageInfo) GetCount() *int32 {
	return s.Count
}

func (s *DescribeImageListResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeImageListResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeImageListResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeImageListResponseBodyPageInfo) SetCount(v int32) *DescribeImageListResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *DescribeImageListResponseBodyPageInfo) SetCurrentPage(v int32) *DescribeImageListResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *DescribeImageListResponseBodyPageInfo) SetPageSize(v int32) *DescribeImageListResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *DescribeImageListResponseBodyPageInfo) SetTotalCount(v int32) *DescribeImageListResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *DescribeImageListResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}
