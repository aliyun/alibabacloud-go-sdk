// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPrecheckResourceCountShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceType(v string) *PrecheckResourceCountShrinkRequest
	GetResourceType() *string
	SetTagResourceMatchersShrink(v string) *PrecheckResourceCountShrinkRequest
	GetTagResourceMatchersShrink() *string
}

type PrecheckResourceCountShrinkRequest struct {
	// The resource type. Optional. If not specified, no restriction is applied to the resource type.
	//
	// example:
	//
	// ACS::ECS::Instance
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The tag resource matchers. Required. The list of rules used to match resources by tag. Each rule includes a key (the tag key), an operator (supports EQUAL for exact match of the tag key and value, KEY_EXIST for the existence of the tag key, and KEY_EXIST_NOT_EQUAL for the existence of the tag key with a mismatched value), and values (the list of tag values).
	//
	// This parameter is required.
	TagResourceMatchersShrink *string `json:"TagResourceMatchers,omitempty" xml:"TagResourceMatchers,omitempty"`
}

func (s PrecheckResourceCountShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s PrecheckResourceCountShrinkRequest) GoString() string {
	return s.String()
}

func (s *PrecheckResourceCountShrinkRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *PrecheckResourceCountShrinkRequest) GetTagResourceMatchersShrink() *string {
	return s.TagResourceMatchersShrink
}

func (s *PrecheckResourceCountShrinkRequest) SetResourceType(v string) *PrecheckResourceCountShrinkRequest {
	s.ResourceType = &v
	return s
}

func (s *PrecheckResourceCountShrinkRequest) SetTagResourceMatchersShrink(v string) *PrecheckResourceCountShrinkRequest {
	s.TagResourceMatchersShrink = &v
	return s
}

func (s *PrecheckResourceCountShrinkRequest) Validate() error {
	return dara.Validate(s)
}
