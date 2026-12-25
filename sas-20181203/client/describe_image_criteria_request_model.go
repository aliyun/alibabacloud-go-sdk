// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageCriteriaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCriteriaScene(v string) *DescribeImageCriteriaRequest
	GetCriteriaScene() *string
	SetResourceDirectoryAccountId(v int64) *DescribeImageCriteriaRequest
	GetResourceDirectoryAccountId() *int64
	SetValue(v string) *DescribeImageCriteriaRequest
	GetValue() *string
}

type DescribeImageCriteriaRequest struct {
	// The filter scenario. When set to IMAGE_ASSET, returns the risk level and repository namespace filter options for the image asset list.
	//
	// example:
	//
	// IMAGE_ASSET
	CriteriaScene              *string `json:"CriteriaScene,omitempty" xml:"CriteriaScene,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The fuzzy match value entered when querying images.
	//
	// > This parameter supports fuzzy queries for image IDs, image tags, image instance IDs, image repository names, image repository IDs, image repository namespaces, image regions, image digests, and image repository types.
	//
	// example:
	//
	// 525
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeImageCriteriaRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageCriteriaRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageCriteriaRequest) GetCriteriaScene() *string {
	return s.CriteriaScene
}

func (s *DescribeImageCriteriaRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageCriteriaRequest) GetValue() *string {
	return s.Value
}

func (s *DescribeImageCriteriaRequest) SetCriteriaScene(v string) *DescribeImageCriteriaRequest {
	s.CriteriaScene = &v
	return s
}

func (s *DescribeImageCriteriaRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageCriteriaRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageCriteriaRequest) SetValue(v string) *DescribeImageCriteriaRequest {
	s.Value = &v
	return s
}

func (s *DescribeImageCriteriaRequest) Validate() error {
	return dara.Validate(s)
}
