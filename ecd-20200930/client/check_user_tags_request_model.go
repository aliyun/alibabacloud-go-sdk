// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckUserTagsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *CheckUserTagsRequest
	GetRegionId() *string
	SetTags(v []*string) *CheckUserTagsRequest
	GetTags() []*string
}

type CheckUserTagsRequest struct {
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shenzhen
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The list of tags.
	//
	// This parameter is required.
	Tags []*string `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s CheckUserTagsRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckUserTagsRequest) GoString() string {
	return s.String()
}

func (s *CheckUserTagsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CheckUserTagsRequest) GetTags() []*string {
	return s.Tags
}

func (s *CheckUserTagsRequest) SetRegionId(v string) *CheckUserTagsRequest {
	s.RegionId = &v
	return s
}

func (s *CheckUserTagsRequest) SetTags(v []*string) *CheckUserTagsRequest {
	s.Tags = v
	return s
}

func (s *CheckUserTagsRequest) Validate() error {
	return dara.Validate(s)
}
