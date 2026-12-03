// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUserTagsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *CreateUserTagsRequest
	GetRegionId() *string
	SetTags(v []*string) *CreateUserTagsRequest
	GetTags() []*string
}

type CreateUserTagsRequest struct {
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The list of user tags to create.
	//
	// This parameter is required.
	Tags []*string `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s CreateUserTagsRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateUserTagsRequest) GoString() string {
	return s.String()
}

func (s *CreateUserTagsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateUserTagsRequest) GetTags() []*string {
	return s.Tags
}

func (s *CreateUserTagsRequest) SetRegionId(v string) *CreateUserTagsRequest {
	s.RegionId = &v
	return s
}

func (s *CreateUserTagsRequest) SetTags(v []*string) *CreateUserTagsRequest {
	s.Tags = v
	return s
}

func (s *CreateUserTagsRequest) Validate() error {
	return dara.Validate(s)
}
