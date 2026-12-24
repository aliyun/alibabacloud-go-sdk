// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImageInstanceId(v string) *DescribeImageRequest
	GetImageInstanceId() *string
	SetImageRegionId(v string) *DescribeImageRequest
	GetImageRegionId() *string
	SetImageRepoId(v string) *DescribeImageRequest
	GetImageRepoId() *string
	SetImageTag(v string) *DescribeImageRequest
	GetImageTag() *string
	SetResourceDirectoryAccountId(v int64) *DescribeImageRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeImageRequest struct {
	// The ID of the Container Registry Enterprise Edition instance. The ID is in the cri-xxx format.
	//
	// > You can obtain the instance ID by calling the ListInstance operation of Container Registry. The SAS asset ID returned by DescribeImageInstances is not applicable to this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// cri-hfs6gaawhyu6****
	ImageInstanceId *string `json:"ImageInstanceId,omitempty" xml:"ImageInstanceId,omitempty"`
	// The region ID of the Container Registry Enterprise Enterprise instance.
	//
	// > The region ID must be the same as the region where the Enterprise Enterprise instance specified by ImageInstanceId is deployed, such as cn-hangzhou.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	ImageRegionId *string `json:"ImageRegionId,omitempty" xml:"ImageRegionId,omitempty"`
	// The ID of the Container Registry Enterprise Edition repository. The ID is in the crr-xxx format.
	//
	// > You can obtain the repository ID by calling the ListRepository operation of Container Registry. The repository ID returned by DescribeImageInstances is not applicable to this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// crr-7i88t7lx3fmf****
	ImageRepoId *string `json:"ImageRepoId,omitempty" xml:"ImageRepoId,omitempty"`
	// The tag of the image in the Container Registry Enterprise Edition repository.
	//
	// > You can obtain the image tag by calling the ListRepoTag operation of Container Registry. The server verifies that the tag exists in the specified repository.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1.8.0.15
	ImageTag                   *string `json:"ImageTag,omitempty" xml:"ImageTag,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeImageRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageRequest) GetImageInstanceId() *string {
	return s.ImageInstanceId
}

func (s *DescribeImageRequest) GetImageRegionId() *string {
	return s.ImageRegionId
}

func (s *DescribeImageRequest) GetImageRepoId() *string {
	return s.ImageRepoId
}

func (s *DescribeImageRequest) GetImageTag() *string {
	return s.ImageTag
}

func (s *DescribeImageRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageRequest) SetImageInstanceId(v string) *DescribeImageRequest {
	s.ImageInstanceId = &v
	return s
}

func (s *DescribeImageRequest) SetImageRegionId(v string) *DescribeImageRequest {
	s.ImageRegionId = &v
	return s
}

func (s *DescribeImageRequest) SetImageRepoId(v string) *DescribeImageRequest {
	s.ImageRepoId = &v
	return s
}

func (s *DescribeImageRequest) SetImageTag(v string) *DescribeImageRequest {
	s.ImageTag = &v
	return s
}

func (s *DescribeImageRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageRequest) Validate() error {
	return dara.Validate(s)
}
