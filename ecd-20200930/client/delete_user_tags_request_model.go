// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteUserTagsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *DeleteUserTagsRequest
	GetRegionId() *string
	SetTags(v []*string) *DeleteUserTagsRequest
	GetTags() []*string
}

type DeleteUserTagsRequest struct {
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The list of user tags to delete.
	//
	// This parameter is required.
	Tags []*string `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s DeleteUserTagsRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteUserTagsRequest) GoString() string {
	return s.String()
}

func (s *DeleteUserTagsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteUserTagsRequest) GetTags() []*string {
	return s.Tags
}

func (s *DeleteUserTagsRequest) SetRegionId(v string) *DeleteUserTagsRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteUserTagsRequest) SetTags(v []*string) *DeleteUserTagsRequest {
	s.Tags = v
	return s
}

func (s *DeleteUserTagsRequest) Validate() error {
	return dara.Validate(s)
}
