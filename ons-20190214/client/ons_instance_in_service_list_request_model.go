// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnsInstanceInServiceListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetNeedResourceInfo(v bool) *OnsInstanceInServiceListRequest
	GetNeedResourceInfo() *bool
	SetTag(v []*OnsInstanceInServiceListRequestTag) *OnsInstanceInServiceListRequest
	GetTag() []*OnsInstanceInServiceListRequestTag
}

type OnsInstanceInServiceListRequest struct {
	// Specifies whether to return resource statistics information, including the number of topics and the number of consumer groups in the instance.
	//
	// example:
	//
	// true
	NeedResourceInfo *bool `json:"NeedResourceInfo,omitempty" xml:"NeedResourceInfo,omitempty"`
	// The list of tags bound to the instances. The list can contain a maximum of 20 elements.
	Tag []*OnsInstanceInServiceListRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s OnsInstanceInServiceListRequest) String() string {
	return dara.Prettify(s)
}

func (s OnsInstanceInServiceListRequest) GoString() string {
	return s.String()
}

func (s *OnsInstanceInServiceListRequest) GetNeedResourceInfo() *bool {
	return s.NeedResourceInfo
}

func (s *OnsInstanceInServiceListRequest) GetTag() []*OnsInstanceInServiceListRequestTag {
	return s.Tag
}

func (s *OnsInstanceInServiceListRequest) SetNeedResourceInfo(v bool) *OnsInstanceInServiceListRequest {
	s.NeedResourceInfo = &v
	return s
}

func (s *OnsInstanceInServiceListRequest) SetTag(v []*OnsInstanceInServiceListRequestTag) *OnsInstanceInServiceListRequest {
	s.Tag = v
	return s
}

func (s *OnsInstanceInServiceListRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type OnsInstanceInServiceListRequestTag struct {
	// The tag key of the instance. **Key*	- and **Value*	- must be both specified or both left empty. If both are specified, instances are filtered based on the tag. If neither is specified, all instances are queried.
	//
	// - If this value is specified, it cannot be an empty string.
	//
	// - The value can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// CartService
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the resource. **Key*	- and **Value*	- must be both specified or both left empty. If both are specified, instances are filtered based on the tag. If neither is specified, all instances are queried.
	//
	// - If this value is specified, it can be an empty string.
	//
	// - The value can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// SericeA
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s OnsInstanceInServiceListRequestTag) String() string {
	return dara.Prettify(s)
}

func (s OnsInstanceInServiceListRequestTag) GoString() string {
	return s.String()
}

func (s *OnsInstanceInServiceListRequestTag) GetKey() *string {
	return s.Key
}

func (s *OnsInstanceInServiceListRequestTag) GetValue() *string {
	return s.Value
}

func (s *OnsInstanceInServiceListRequestTag) SetKey(v string) *OnsInstanceInServiceListRequestTag {
	s.Key = &v
	return s
}

func (s *OnsInstanceInServiceListRequestTag) SetValue(v string) *OnsInstanceInServiceListRequestTag {
	s.Value = &v
	return s
}

func (s *OnsInstanceInServiceListRequestTag) Validate() error {
	return dara.Validate(s)
}
